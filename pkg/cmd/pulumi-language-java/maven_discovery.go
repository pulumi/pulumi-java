// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/pulumi/pulumi-java/pkg/internal/executors"
	"github.com/pulumi/pulumi/sdk/v3/go/common/resource/plugin"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/logging"
)

// Generated projects have a known, single-module POM and a conventional output directory.
// Keep their resolved classpath only for this host's lifetime, not in the project or a global cache.
// Arbitrary Maven projects can customize exec:java's classloader, JVM and lifecycle, so they must
// continue to use Maven for discovery.
type generatedMavenProject struct {
	mu        sync.Mutex
	pom       []byte
	classpath string
}

func (host *javaLanguageHost) trackGeneratedMavenProject(dir string) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return
	}
	pom, err := os.ReadFile(filepath.Join(dir, "pom.xml"))
	if err != nil {
		host.generatedMavenProjects.Delete(dir)
		return
	}
	host.generatedMavenProjects.Store(dir, &generatedMavenProject{pom: pom})
}

func (host *javaLanguageHost) invalidateGeneratedMavenClasspath(dir string) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return
	}
	if value, ok := host.generatedMavenProjects.Load(dir); ok {
		project := value.(*generatedMavenProject)
		project.mu.Lock()
		project.classpath = ""
		project.mu.Unlock()
	}
}

func (host *javaLanguageHost) generatedMavenProjectForDiscovery(
	opts executors.JavaExecutorOptions, dir string,
) (*generatedMavenProject, string) {
	if opts.Binary != "" || opts.UseExecutor != "" {
		return nil, ""
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, ""
	}
	value, ok := host.generatedMavenProjects.Load(dir)
	if !ok {
		return nil, ""
	}
	project := value.(*generatedMavenProject)
	pom, err := os.ReadFile(filepath.Join(dir, "pom.xml"))
	if err != nil || !bytes.Equal(pom, project.pom) {
		return nil, ""
	}
	// Do not bypass wrapper scripts or additional Maven/JVM configuration, including that
	// inherited from an enclosing checkout. The generated POM alone cannot describe it.
	if _, err := os.Stat(filepath.Join(dir, "mvnw")); !os.IsNotExist(err) {
		return nil, ""
	}
	for parent := dir; ; parent = filepath.Dir(parent) {
		if _, err := os.Stat(filepath.Join(parent, ".mvn")); !os.IsNotExist(err) {
			return nil, ""
		}
		if filepath.Dir(parent) == parent {
			break
		}
	}
	if os.Getenv("MAVEN_OPTS") != "" || os.Getenv("MAVEN_ARGS") != "" {
		return nil, ""
	}
	return project, dir
}

func (host *javaLanguageHost) discoverGeneratedMavenPackages(
	ctx context.Context, opts executors.JavaExecutorOptions, maven, dir string,
) ([]plugin.PulumiPluginJSON, bool) {
	project, dir := host.generatedMavenProjectForDiscovery(opts, dir)
	if project == nil {
		return nil, false
	}

	// Maven uses JAVA_HOME when present, which need not match java on PATH.
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		java = filepath.Join(home, "bin", "java")
	}
	java, err := exec.LookPath(java)
	if err != nil {
		return nil, false
	}
	output, err := project.discover(ctx, dir, maven, java, host.runJavaCommand)
	var packages []plugin.PulumiPluginJSON
	if err == nil {
		err = json.Unmarshal([]byte(output.stdout), &packages)
	}
	if err != nil {
		// Discovery remains advisory. If the fast path is unsupported, use the existing Maven
		// implementation, and don't keep paying for a failed attempt on subsequent requests.
		logging.V(5).Infof("Direct Maven package discovery failed, falling back to Maven: %v", err)
		host.generatedMavenProjects.Delete(dir)
		return nil, false
	}
	return packages, true
}

func (project *generatedMavenProject) discover(
	ctx context.Context, dir, maven, java string,
	run func(context.Context, string, string, []string, bool) (javaCommandResponse, error),
) (javaCommandResponse, error) {
	project.mu.Lock()
	defer project.mu.Unlock()

	if project.classpath == "" {
		file, err := os.CreateTemp("", "pulumi-java-classpath-*")
		if err != nil {
			return javaCommandResponse{}, err
		}
		defer os.Remove(file.Name())
		if err := file.Close(); err != nil {
			return javaCommandResponse{}, err
		}
		_, err = run(ctx, dir, maven, []string{
			"-Dorg.slf4j.simpleLogger.logFile=System.err", "--no-transfer-progress",
			"compile", "dependency:build-classpath", "-Dmdep.outputFile=" + file.Name(),
		}, true)
		if err != nil {
			return javaCommandResponse{}, err
		}
		classpath, err := os.ReadFile(file.Name())
		if err != nil {
			return javaCommandResponse{}, err
		}
		if strings.TrimSpace(string(classpath)) == "" {
			return javaCommandResponse{}, fmt.Errorf("Maven returned an empty classpath")
		}
		project.classpath = filepath.Join(dir, "target", "classes") +
			string(os.PathListSeparator) + strings.TrimSpace(string(classpath))
	}
	return run(ctx, dir, java, []string{
		"-cp", project.classpath, "com.pulumi.bootstrap.internal.Main", "packages",
	}, true)
}
