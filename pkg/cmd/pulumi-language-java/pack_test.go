// Copyright 2026, Pulumi Corporation. All rights reserved.

package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPackPublishesBeforeReadingPOM(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell executable")
	}
	for _, name := range []string{"generated-sdk", "pulumi"} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			bin := filepath.Join(dir, "bin")
			source := filepath.Join(dir, "source")
			require.NoError(t, os.MkdirAll(bin, 0o700))
			require.NoError(t, os.MkdirAll(filepath.Join(source, "pulumi"), 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(source, "pulumi", "build.gradle"), nil, 0o600))
			log := filepath.Join(dir, "commands")
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("COMMAND_LOG", log)
			t.Setenv("PROJECT_NAME", name)
			//nolint:gosec // The test double must be executable; only its owner has access.
			require.NoError(t, os.WriteFile(filepath.Join(bin, "gradle"), []byte(`#!/bin/sh
printf '%s\n' "$*" >> "$COMMAND_LOG"
if [ "$1" = properties ]; then
  printf 'name: %s\n' "$PROJECT_NAME"
  exit 0
fi
if [ "$2" != publishToMavenLocal ]; then exit 1; fi
publication=mainPublication
if [ "$PROJECT_NAME" = pulumi ]; then
  [ "${PWD##*/}" = pulumi ] || exit 1
  publication=gpr
fi
mkdir -p "build/publications/$publication"
printf '<project><groupId>com.example</groupId><artifactId>sdk</artifactId>
<version>1.2.3</version></project>' > "build/publications/$publication/pom-default.xml"
`), 0o700))
			host := &javaLanguageHost{}
			response, err := host.Pack(context.Background(), &pulumirpc.PackRequest{
				PackageDirectory: source, DestinationDirectory: dir,
			})
			require.NoError(t, err)
			assert.Equal(t, "com.example:sdk:1.2.3:"+filepath.Join(dir, "repo"), response.ArtifactPath)
			commands, err := os.ReadFile(log)
			require.NoError(t, err)
			assert.Equal(t, []string{
				"properties", "-Dmaven.repo.local=" + filepath.Join(dir, "repo") + " publishToMavenLocal",
			}, strings.Split(strings.TrimSpace(string(commands)), "\n"))
			assert.NoDirExists(t, filepath.Join(source, "build"))
		})
	}
}
