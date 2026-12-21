# Impact in pulumi-java

## Always a person's call

Raise a `reviewer-confirm` finding for each change below, even when the change is correct and only
adds to the API. The API is stable, and a version on Maven Central can't be taken back, so a revert
does not undo it. Name `pulumi/iac-core` as the decider. Ask if Pulumi should commit to the new API,
and list what changed.

- **The Java SDK API.** `sdk/java/pulumi/api/pulumi.api` records it. The package
  `com.pulumi.codegen.internal` is exempt: it holds the helpers that generated code calls. A line in
  `pulumi.api` belongs to the class declaration above it, so find the class before you decide.
- **The API of generated SDKs.** A change to SDK generation (`pkg/codegen/java/gen.go` and the files
  it uses) that adds, removes, renames or retypes a public class, method, constructor or annotation
  in generated SDKs. The evidence is a changed snapshot under
  `pkg/cmd/pulumi-language-java/testdata/sdks/`, or a changed non-program snapshot under
  `pkg/codegen/testing/test/testdata/`. A snapshot that is new because the PR enables a new test is
  not a change.

## Low impact: program generation

`pkg/codegen/java/gen_program*.go` writes example programs and `pulumi convert` output. The user reads
and edits that output, and a revert fixes the next run. Do not ask for a person's call because many
programs use this code. Wrong output is still a defect.

## Golden files of other tests

A program generation change must not change the golden programs of tests that the PR does not target.
The targeted tests are those whose `expectedFailures` entry the PR removes from
`pkg/cmd/pulumi-language-java/language_test.go`, or that the PR description names.

Golden programs are in `pkg/cmd/pulumi-language-java/testdata/projects/` and in the `*-pp/java/`
directories under `pkg/codegen/testing/test/testdata/`.

For each other golden program that changes, compare it before and after:

- **Clearly better:** the new program fixes wrong behavior, compiles where the old one did not, or is
  simpler with the same behavior. Do not raise a finding.
- **Anything else, which includes a neutral change:** raise a `strong-want` finding. Cite the golden
  file, quote the change, and name the generator line that causes it. In `what_breaks`, say what gets
  worse for a user who converts that program.
