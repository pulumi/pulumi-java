# Architecture in pulumi-java

## Fix the layer that has the bug

Generated programs, generated SDKs and the Java SDK are separate layers. If program generation works
around wrong behavior in a generated SDK or the Java SDK, raise a `strong-want` finding under
`model-fidelity`. The defect is this PR's choice of layer, not the older bug, so do not report it as
a problem that predates the PR. A user who writes Java by hand still hits the bug. Name the layer
that needs the fix.
