// Copyright 2024, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3"

	"github.com/pulumi/pulumi/sdk/v3/go/common/util/contract"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/fsutil"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/rpcutil"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	testingrpc "github.com/pulumi/pulumi/sdk/v3/proto/go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TestLanguage runs the language conformance test suite against the Java language host.
func TestLanguage(t *testing.T) {
	t.Parallel()

	engineAddress, engine := runTestingHost(t)

	tests, err := engine.GetLanguageTests(context.Background(), &testingrpc.GetLanguageTestsRequest{})
	require.NoError(t, err)

	cancel := make(chan bool)

	rootDir := t.TempDir()

	// Boot up the Java language host.
	handle, err := rpcutil.ServeWithOptions(rpcutil.ServeOptions{
		Init: func(srv *grpc.Server) error {
			host := newLanguageHost(
				engineAddress,
				"", /*tracing*/
				"", /*otel*/
			)

			pulumirpc.RegisterLanguageRuntimeServer(srv, host)
			return nil
		},
		Cancel: cancel,
	})
	require.NoError(t, err)

	snapshotDir := "./testdata/"
	coreSDKDirectory := t.TempDir()

	// When building the core SDK normally, the Protobuf Gradle plugin takes care of generating code from .proto files
	// via a relative reference to the pulumi submodule that looks something like $rootDir/../../pulumi/proto. For this
	// build process to work when Gradle is run as part of the LanguageRuntime.Pack RPC method, which the conformance
	// tests use, we need to set up the directory structure just right before we pass a path to Pack. To this end we
	// explicitly copy the core SDK source and appropriate .proto files over so that the structure lines up just so.
	// This is a bit of a hack but works fine for now.
	err = fsutil.CopyFile(coreSDKDirectory, "../../../sdk/java", nil)
	require.NoError(t, err)
	err = fsutil.CopyFile(filepath.Join(coreSDKDirectory, "pulumi", "src", "main", "proto"), "../../../pulumi/proto", nil)
	require.NoError(t, err)

	prepare, err := engine.PrepareLanguageTests(context.Background(), &testingrpc.PrepareLanguageTestsRequest{
		LanguagePluginName:   "java",
		LanguagePluginTarget: fmt.Sprintf("127.0.0.1:%d", handle.Port),
		TemporaryDirectory:   rootDir,
		SnapshotDirectory:    snapshotDir,
		CoreSdkDirectory:     coreSDKDirectory,
		CoreSdkVersion:       sdk.Version.String(),
		SnapshotEdits: []*testingrpc.PrepareLanguageTestsRequest_Replacement{
			// build.gradle and pom.xml files generated as part of conformance tests will reference local/alpha versions
			// of the core Pulumi SDK. We'll rewrite these since they'll change as the version of this repository moves
			// forward.
			{
				Path:        "build.gradle",
				Pattern:     `implementation\("com.pulumi:pulumi:.*"\)`,
				Replacement: `implementation("com.pulumi:pulumi:CORE.VERSION")`,
			},
			{
				Path:        "pom.xml",
				Pattern:     `(?m)(<artifactId>pulumi</artifactId>[\s]*)<version>.*</version>`,
				Replacement: `$1<version>CORE.VERSION</version>`,
			},

			// build.gradle and pom.xml files generated as part of conformance tests will reference local Maven
			// repositories containing built artifacts, such as the core SDK and provider SDKs used in the test. We'll
			// rewrite these paths out since they'll change every time we run the tests.
			{
				Path:        "build.gradle",
				Pattern:     `url\("([^h]|h[^t]|ht[^t]|htt[^p]).*"\)`,
				Replacement: `url("REPOSITORY")`,
			},
			{
				Path:        "pom.xml",
				Pattern:     "<url>file://.*</url>",
				Replacement: "<url>REPOSITORY</url>",
			},
		},
		LanguageInfo: "{\"use-exectutor\":\"mvn\"}",
	})
	require.NoError(t, err)

	for _, tt := range tests.Tests {
		tt := tt
		t.Run(tt, func(t *testing.T) {
			t.Parallel()

			if expected, ok := expectedFailures[tt]; ok {
				t.Skipf("Skipping known failure: %s", expected)
			}

			result, err := engine.RunLanguageTest(context.Background(), &testingrpc.RunLanguageTestRequest{
				Token: prepare.Token,
				Test:  tt,
			})

			require.NoError(t, err)
			for _, msg := range result.Messages {
				t.Log(msg)
			}
			t.Logf("stdout: %s", result.Stdout)
			t.Logf("stderr: %s", result.Stderr)
			assert.True(t, result.Success)
		})
	}

	t.Cleanup(func() {
		close(cancel)
		assert.NoError(t, <-handle.Done)
	})
}

// expectedFailures maps the set of conformance tests we expect to fail to reasons they currently do so, so that we may
// skip them with an informative message until they are fixed.
var expectedFailures = map[string]string{
	"l1-builtin-try":                         "#1683 Fix l1-builtin-try/can",
	"l1-builtin-can":                         "#1683 Fix l1-builtin-try/can",
	"l1-keyword-overlap":                     "#1681 Fix l1-keyword-overlap",
	"l1-output-string":                       "#1562 Large string literals are not generated correctly",
	"l1-proxy-index":                         "compilation error",
	"l2-component-call-simple":               "#1680 Fix l2-component-call-simple",
	"l2-resource-option-deleted-with":        "#1682 Fix l2-resource-option-deleted-with",
	"l2-invoke-secrets":                      "#1563 Invoke argument and result handling",
	"l2-provider-call":                       "invalid token",
	"l2-provider-call-explicit":              "invalid token",
	"l2-provider-grpc-config-schema-secret":  "#1568 Don't generate duplicate files",
	"l2-provider-grpc-config-secret":         "#1568 Don't generate duplicate files",
	"l2-provider-grpc-config":                "#1568 Don't generate duplicate files",
	"l2-proxy-index":                         "compilation error",
	"l2-component-component-resource-ref":    "components with resources as inputs/outputs not supported",
	"l2-component-program-resource-ref":      "components with resources as inputs/outputs not supported",
	"l2-resource-secret":                     "#1564 Fix l2-resource-secret",
	"l2-namespaced-provider":                 "components with resources as inputs/outputs not supported",
	"l2-component-property-deps":             "compilation error",
	"l2-parameterized-resource":              "compilation error",
	"l2-explicit-providers":                  "should have 6 item(s), but has 7",
	"l2-invoke-scalar":                       "exception at runtime",
	"l3-component-simple":                    "compilation error",
	"l1-builtin-project-root-main":           "test failing",
	"l2-union":                               "test failing",
	"policy-simple":                          "test failing",
	"policy-dryrun":                          "test failing",
	"policy-config-schema":                   "test failing",
	"policy-config":                          "test failing",
	"policy-stack-config":                    "test failing",
	"policy-enforcement-config":              "test failing",
	"policy-remediate":                       "test failing",
	"policy-invalid":                         "https://github.com/pulumi/pulumi-java/issues/1998",
	"l2-invoke-scalars":                      "not implemented",
	"l2-invoke-output-only":                  "not implemented",
	"l2-parameterized-invoke":                "not implemented",
	"l2-resource-option-version-sdk":         "https://github.com/pulumi/pulumi-java/issues/1996",
	"l3-range-resource-output-traversal":     "https://github.com/pulumi/pulumi-java/issues/1997",
	"l2-resource-option-plugin-download-url": "https://github.com/pulumi/pulumi-java/issues/1999",
	"l2-resource-option-env-var-mappings":    "https://github.com/pulumi/pulumi-java/issues/2006",
	"l1-elide-index":                         "https://github.com/pulumi/pulumi-java/issues/2017",
	"l2-elide-index":                         "https://github.com/pulumi/pulumi-java/issues/2016",
	"l2-enum":                                "https://github.com/pulumi/pulumi-java/issues/2018",
	"l2-module-format":                       "https://github.com/pulumi/pulumi-java/issues/2019",
	"l2-resource-names":                      "https://github.com/pulumi/pulumi-java/issues/2020",
	"l2-discriminated-union":                 "https://github.com/pulumi/pulumi-java/issues/2021",
	"policy-stack-tags":                      "https://github.com/pulumi/pulumi-java/issues/2022",
	"policy-analyze-stack":                   "no policy pack support (added in v3.258.0)",
	"policy-resource-metadata":               "no policy pack support (added in v3.259.0)",
	"l1-component-sourceless":                "local PCL components not generated; sourceless component is dropped from the program (added in v3.259.0)",    //nolint:lll
	"l3-map-keys":                            "compilation error: cannot find symbol: variable cmp; local PCL components not generated (added in v3.259.0)", //nolint:lll
	"provider-resource-component":            "not implemented",
	"provider-alias-component":               "not implemented",
	"provider-replacement-trigger-component": "https://github.com/pulumi/pulumi-java/issues/2007",
	"provider-depends-on-component":          "https://github.com/pulumi/pulumi-java/issues/2023",
	"provider-ignore-changes-component":      "https://github.com/pulumi/pulumi-java/issues/2024",
	"l1-config-secret":                       "compilation error: applyValue called on plain String",
	"l1-builtin-object":                      "compilation error: illegal start of expression",
	"l2-builtin-object":                      "compilation error: illegal start of expression",
	"l3-range":                               "compilation error: KeyedValue.of() expects Iterable, got String",
	"l1-builtin-list":                        "compilation error: array indexing on String",
	"l2-resource-elide-unknowns":             "compilation error: array indexing on List and missing .x() method on Map", //nolint:lll
	"l1-builtin-require-pulumi-version":      "requirePulumiVersion method not found on DeploymentInstance",
	"l2-resource-name-type":                  "TODO: call pulumiResourceName/pulumiResourceType not implemented",
	"l2-resource-any":                        "compilation error: any-typed property generates a multi-argument .value() call",                       //nolint:lll
	"l2-config-default-from-invoke":          "compilation error: .result() called on Output<MyInvokeResult> without applyValue",                     //nolint:lll
	"l2-primitive-ref-optional":              "compilation error: illegal start of expression in generated program",                                  //nolint:lll
	"l2-provider-config-enum":                "enum-typed provider output not round-tripped as resource input (theEnum missing from state)",          //nolint:lll
	"l2-resource-schema-secret":              "stack outputs from schema-secret properties are not marked secret (topLevelElided/topLevelNotElided)", //nolint:lll
	"l2-resource-option-replace-with":        "replaceWith method not found on CustomResourceOptions.Builder",
	"l2-resource-option-alias":               "noParent method not found on Alias.Builder",
	"l3-splat":                               "compilation error",
	"l2-snake-names":                         "compilation error",
	"l3-for-resource":                        "compilation error",
	"l2-logical-name":                        "compilation error",
	"l3-deferred-outputs":                    "missing expected dependency simple",
	"l1-builtin-to-json":                     "compilation error",
	"l2-invoke-dependencies":                 "invokes with arguments depending on resources pending creation are not deferred", //nolint:lll
	"l2-invoke-depends-on-component":         "invokes depending on remote components pending creation are not deferred",        //nolint:lll
	"l2-target-up-skipped-create-output":     "NullPointerException applying the output of a resource skipped via --target",     //nolint:lll
	"l3-component-provider-inheritance":      "compilation error: reference to undefined withProviders variable",
	"l2-raw-string-bytes":                    "SDK does not implement accepts_byte_string/ByteString sig for non-UTF8 strings (added in v3.255.0)",        //nolint:lll
	"l3-component-invoke":                    "local PCL components not generated; missing expected dependency multi-argument-invoke (added in v3.255.0)", //nolint:lll
	"l2-resource-asset-archive":              "compilation error",
	"l3-for":                                 "ForExpression not implemented",
	"l2-resource-config-objects":             "compilation error: type mismatch in config object arguments",
	"l2-resource-config-primitives":          "compilation error: type mismatch in config primitive arguments",
	"l3-rewrite-conversions":                 "expected 5 resources in snapshot but only got 2",
	"l1-builtin-sha1":                        "compilation error: cannot find symbol computeSHA1",
	"l2-resource-optional":                   "compilation error: syntax errors in generated code",
	"l2-resource-primitive-defaults":         "compilation error: syntax errors in generated code",
	"l3-component-config-objects":            "missing expected dependency primitive",
	"l3-component-config-primitives":         "missing expected package primitive-7.0.0",
	"l3-range-parent-scope":                  "compilation error: syntax errors in generated code",
	"l1-builtin-file":                        "compilation error: cannot find symbol",
	"l3-range-ref":                           "compilation error: bad operand types for binary operator '<'",
	"l3-range-bool-ref":                      "compilation error: bad operand types for binary operator '<' (added in 3.248)",                                  //nolint:lll
	"l3-range-list-ref":                      "compilation error: cannot find symbol on ranged resource references (added in 3.248)",                           //nolint:lll
	"l3-range-map-ref":                       "compilation error: cannot find symbol on ranged resource references (added in 3.248)",                           //nolint:lll
	"l3-range-invoke-output-traversal":       "compilation error: cannot find symbol on ranged invoke output traversal (added in 3.250)",                       //nolint:lll
	"l3-component-provider":                  "compilation error: cannot find symbol myComponent, the component declaration is not generated (added in 3.253)", //nolint:lll
	"l1-for-expression":                      "ForExpression not implemented, outputs are literal \"TODO: ForExpression\" strings (added in 3.257)",            //nolint:lll
	"l2-reserved-names":                      "compilation error: cannot find symbol variable ElementTypeArgs (added in 3.257)",                                //nolint:lll
	"l2-resource-hook-panic":                 "update succeeds instead of bailing when an after hook panics (added in 3.257)",                                  //nolint:lll

	"l2-resource-primitive-conversions":      "Failure after updating to 3.232",
	"l3-component-primitive-conversions":     "Failure after updating to 3.232",
	"l2-name-conflicts":                      "Failure after updating to 3.232",
	"l1-builtin-stash":                       "Failure after updating to 3.232",
	"l3-component-nested":                    "Failure after updating to 3.232",
	"l2-id-type":                             "Failure after updating to 3.232",
	"l2-resource-option-replacement-trigger": "Failure after updating to 3.232",
	"l1-builtin-min-max":                     "Failure after updating to 3.232",
	"l2-index-mod":                           "Failure after updating to 3.232",
	"l2-resource-option-hooks":               "Failure after updating to 3.232",

	"l2-resource-read":                "read resource not implemented (added in 3.234)",
	"l2-component-call-plain":         "plain provider call not implemented (added in 3.234)",
	"provider-builtin-info-component": "language component providers not implemented (added in 3.234)",

	"l1-config-types-optional":       "Failure after updating to 3.239",
	"l2-map-keys-adversarial":        "Failure after updating to 3.239",
	"l2-resource-hook-ignore-errors": "Failure after updating to 3.239",
	"l2-resource-hook-after-failure": "Failure after updating to 3.239",

	"l1-expand-final": "not implemented",

	"l3-resource-keyword-overlap": "compilation error: keyword overlap generates undefined symbol (added in 3.247)",

	"l2-recover-invoke": "recover intrinsic not implemented in programgen (added in 3.252, renamed in 3.269)",

	"l2-resource-hook-on-error": "resource hooks not implemented in programgen, the hook is dropped from the generated program (added in 3.254)", //nolint:lll

	"l2-kebab-names":                    "compilation error: kebab-case resource/type/function names generate identifiers containing hyphens (extended in 3.260)",  //nolint:lll
	"l2-large-map":                      "compilation error: import of the Map resource is ambiguous with java.util.Map in the generated program (added in 3.260)", //nolint:lll
	"l2-map-keys-invoke-call":           "call expressions not implemented in programgen, outputs are literal \"TODO: call call\" strings (added in 3.260)",        //nolint:lll
	"l2-discriminated-union-marked-key": "compilation error: programgen passes output union types where input Args types are expected (added in 3.260)",            //nolint:lll
	"l2-resource-read-unknown":          "read resource not implemented, the res declaration is dropped from the generated program (added in 3.260)",               //nolint:lll

	"l2-resource-read-depends-on": "read resource not implemented, the res declaration is dropped from the generated program (added in 3.264)", //nolint:lll

	"l1-builtin-range":                        "range intrinsic not implemented in programgen, outputs are unclosed \"TODO: Range\" string literals (added in 3.265)",         //nolint:lll
	"l2-failed-create-continue-on-error-read": "read resource not implemented, the res and res_prop_dep declarations are dropped from the generated program (added in 3.265)", //nolint:lll

	"l2-invoke-per-value-deps": "SDK does not negotiate OutputValues on invoke, so invoke results depend on every argument instead of per value (added in 3.268)", //nolint:lll

	"l2-call-per-value-deps": "call expressions not implemented in programgen, outputs are literal \"TODO: call call\" strings (added in 3.269)", //nolint:lll

	"l2-failed-create-downstream-continue-on-error": "SDK halts the program when a dependency fails to create, so stack output failingValue is never registered (added in 3.271)", //nolint:lll
	"l2-failed-read-continue-on-error":              "read resource not implemented, the failing declaration is dropped from the generated program (added in 3.271)",              //nolint:lll
	"l2-resource-read-id-rewrite":                   "read resource not implemented, the res and unknownRes declarations are dropped from the generated program (added in 3.271)", //nolint:lll

	"l2-failed-create-component-continue-on-error": "SDK registers dependent although the remote component it depends on failed to create, expected dependent to be skipped (added in 3.272)", //nolint:lll
	"policy-unknowns": "no policy pack support: policy packs specified but no policy pack directory given (added in 3.272)", //nolint:lll

	"l1-operator-precedence": "programgen drops the parentheses around a conditional used as a conditional's condition, so conditionalCondition is false instead of \"no\" (added in 3.273)", //nolint:lll
	"l2-resource-exists":     "resourceExists intrinsic not implemented in programgen, outputs are literal \"TODO: call resourceExists\" strings (added in 3.273)",                           //nolint:lll

	"l2-resource-ref-in-object-type": "missing objectref SDK snapshot under testdata/sdks/objectref-62.0.0, codegen for the new objectref schema has not been generated yet (added in 3.275)", //nolint:lll

	"l2-failed-create-component-shutdown": "SDK fails with \"resource monitor shut down while waiting for construct to complete\" after a component fails to create (added in 3.279)",    //nolint:lll
	"l2-resource-array-or-any-object":     "compilation error: programgen passes list elements as varargs to a builder method that takes Either<List<ItemArgs>,Object> (added in 3.279)", //nolint:lll
	"l2-resource-array-or-any-primitive":  "compilation error: programgen passes list elements as varargs to a builder method that takes Either<List<String>,Object> (added in 3.279)",   //nolint:lll
	"provider-nested-construct-failure":   "language component providers not implemented: provider nested-failure needs a language providers directory (added in 3.279)",                 //nolint:lll
}

// runTestingHost boots up a new instance of the language conformance test runner, `pulumi-test-language`, as well as a
// fake Pulumi engine for collecting logs. It returns the address of the fake engine and a connection to the test runner
// that can be used to manage a test suite run.
func runTestingHost(t *testing.T) (string, testingrpc.LanguageTestClient) {
	// We can't just go run the pulumi-test-language package because of
	// https://github.com/golang/go/issues/39172, so we build it to a temp file then run that.
	binary := t.TempDir() + "/pulumi-test-language"
	cmd := exec.Command("go", "build", "-o", binary, "github.com/pulumi/pulumi/pkg/v3/testing/pulumi-test-language") //nolint:gosec,lll
	output, err := cmd.CombinedOutput()
	t.Logf("build output: %s", output)
	require.NoError(t, err)

	cmd = exec.Command(binary)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	stderr, err := cmd.StderrPipe()
	require.NoError(t, err)
	stderrReader := bufio.NewReader(stderr)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		for {
			text, err := stderrReader.ReadString('\n')
			if err != nil {
				wg.Done()
				return
			}
			t.Logf("engine: %s", text)
		}
	}()

	err = cmd.Start()
	require.NoError(t, err)

	stdoutBytes, err := io.ReadAll(stdout)
	require.NoError(t, err)

	address := string(stdoutBytes)

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(rpcutil.OpenTracingClientInterceptor()),
		grpc.WithStreamInterceptor(rpcutil.OpenTracingStreamClientInterceptor()),
		rpcutil.GrpcChannelOptions(),
	)
	require.NoError(t, err)

	client := testingrpc.NewLanguageTestClient(conn)

	t.Cleanup(func() {
		assert.NoError(t, cmd.Process.Kill())
		wg.Wait()
		// We expect this to error because we just killed it.
		contract.IgnoreError(cmd.Wait())
	})

	return address, client
}
