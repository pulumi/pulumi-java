// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/pulumi/pulumi-java/pkg/internal/executors"
	"github.com/pulumi/pulumi-java/pkg/internal/fsys"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGeneratedMavenClasspathReuse(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	project := &generatedMavenProject{}
	var builds, discoveries int
	var classpathFile string
	run := func(_ context.Context, cwd, cmd string, args []string, quiet bool) (javaCommandResponse, error) {
		assert.Equal(t, dir, cwd)
		assert.True(t, quiet)
		if cmd == "mvn" {
			builds++
			assert.Contains(t, args, "compile")
			assert.Contains(t, args, "dependency:build-classpath")
			classpathFile = strings.TrimPrefix(args[len(args)-1], "-Dmdep.outputFile=")
			return javaCommandResponse{}, os.WriteFile(classpathFile, []byte("/sdk/pulumi.jar\n"), 0o600)
		}
		discoveries++
		assert.Equal(t, "/jdk/bin/java", cmd)
		assert.Equal(t, []string{
			"-cp", filepath.Join(dir, "target", "classes") + string(os.PathListSeparator) + "/sdk/pulumi.jar",
			"com.pulumi.bootstrap.internal.Main", "packages",
		}, args)
		return javaCommandResponse{stdout: "[]"}, nil
	}

	// Concurrent discovery requests must share one resolution, not start multiple Maven processes.
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			result, err := project.discover(context.Background(), dir, "mvn", "/jdk/bin/java", run)
			assert.NoError(t, err)
			assert.Equal(t, "[]", result.stdout)
		})
	}
	wg.Wait()
	assert.Equal(t, 1, builds)
	assert.Equal(t, 3, discoveries)
	assert.NoFileExists(t, classpathFile)

	host := &javaLanguageHost{}
	canonical, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	host.generatedMavenProjects.Store(canonical, project)
	host.invalidateGeneratedMavenClasspath(dir)
	_, err = project.discover(context.Background(), dir, "mvn", "/jdk/bin/java", run)
	require.NoError(t, err)
	assert.Equal(t, 2, builds)
}

func TestGeneratedMavenClasspathResolutionFailure(t *testing.T) {
	t.Parallel()
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty classpath", true: "failed compile"}[fail], func(t *testing.T) {
			t.Parallel()
			project := &generatedMavenProject{}
			var classpathFile string
			_, err := project.discover(context.Background(), t.TempDir(), "mvn", "java",
				func(_ context.Context, _, cmd string, args []string, _ bool) (javaCommandResponse, error) {
					assert.Equal(t, "mvn", cmd)
					classpathFile = strings.TrimPrefix(args[len(args)-1], "-Dmdep.outputFile=")
					if fail {
						return javaCommandResponse{}, errors.New("compile failed")
					}
					return javaCommandResponse{}, nil
				})
			require.Error(t, err)
			assert.Empty(t, project.classpath)
			assert.NoFileExists(t, classpathFile)
		})
	}
}

func TestGeneratedMavenDiscoveryEligibility(t *testing.T) {
	// The fast path must not reinterpret custom Maven configuration.
	t.Setenv("MAVEN_OPTS", "")
	t.Setenv("MAVEN_ARGS", "")
	host := &javaLanguageHost{}
	dir := t.TempDir()
	pom := filepath.Join(dir, "pom.xml")
	require.NoError(t, os.WriteFile(pom, []byte("generated POM"), 0o600))
	opts := executors.JavaExecutorOptions{}
	project, _ := host.generatedMavenProjectForDiscovery(opts, dir)
	assert.Nil(t, project, "untracked projects must use Maven")

	host.trackGeneratedMavenProject(dir)
	project, _ = host.generatedMavenProjectForDiscovery(opts, dir)
	require.NotNil(t, project)
	for _, custom := range []executors.JavaExecutorOptions{{Binary: "app.jar"}, {UseExecutor: "mvn"}} {
		got, _ := host.generatedMavenProjectForDiscovery(custom, dir)
		assert.Nil(t, got)
	}

	require.NoError(t, os.WriteFile(pom, []byte("edited POM"), 0o600))
	got, _ := host.generatedMavenProjectForDiscovery(opts, dir)
	assert.Nil(t, got)
	host.trackGeneratedMavenProject(dir)
	got, _ = host.generatedMavenProjectForDiscovery(opts, dir)
	require.NotNil(t, got)
	assert.NotSame(t, project, got, "regeneration starts a new cache entry")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "mvnw"), nil, 0o600))
	got, _ = host.generatedMavenProjectForDiscovery(opts, dir)
	assert.Nil(t, got)
	require.NoError(t, os.Remove(filepath.Join(dir, "mvnw")))
	t.Setenv("MAVEN_OPTS", "-Dcustom=true")
	got, _ = host.generatedMavenProjectForDiscovery(opts, dir)
	assert.Nil(t, got)
	t.Setenv("MAVEN_OPTS", "")
	require.NoError(t, os.Mkdir(filepath.Join(dir, ".mvn"), 0o700))
	got, _ = host.generatedMavenProjectForDiscovery(opts, dir)
	assert.Nil(t, got)
}

func TestGeneratedMavenDiscoveryFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses shell executables")
	}
	t.Setenv("MAVEN_OPTS", "")
	t.Setenv("MAVEN_ARGS", "")
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	require.NoError(t, os.Mkdir(bin, 0o700))
	t.Setenv("JAVA_HOME", dir)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	log := filepath.Join(dir, "commands")
	t.Setenv("COMMAND_LOG", log)
	//nolint:gosec // The test double must be executable; only its owner has access.
	require.NoError(t, os.WriteFile(filepath.Join(bin, "mvn"), []byte(`#!/bin/sh
printf 'mvn\n' >> "$COMMAND_LOG"
for arg in "$@"; do
  case "$arg" in
    -Dmdep.outputFile=*) printf '/sdk/pulumi.jar' > "${arg#*=}"; exit 0 ;;
  esac
done
printf '[{"name":"simple","resource":true,"version":"2.0.0"}]'
`), 0o700))
	//nolint:gosec // The test double must be executable; only its owner has access.
	require.NoError(t, os.WriteFile(filepath.Join(bin, "java"), []byte(`#!/bin/sh
printf 'java\n' >> "$COMMAND_LOG"
exit 1
`), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "pom.xml"), []byte("generated POM"), 0o600))
	host := &javaLanguageHost{}
	host.trackGeneratedMavenProject(dir)
	for range 2 {
		packages, err := host.determinePulumiPackages(context.Background(),
			executors.JavaExecutorOptions{WD: fsys.DirFS(dir)}, dir)
		require.NoError(t, err)
		require.Len(t, packages, 1)
		assert.Equal(t, "simple", packages[0].Name)
	}
	commands, err := os.ReadFile(log)
	require.NoError(t, err)
	assert.Equal(t, "mvn\njava\nmvn\nmvn\n", string(commands))
}
