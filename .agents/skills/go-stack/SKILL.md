---
name: go-stack
description: Select local guidance for Go implementation, review, debugging, planning and explanation in Mapbox TUI.
---

# Go workflow

Read the [project rules](../../../AGENTS.md), the request and the affected
callers. Check [go.mod](../../../go.mod) and the [Makefile](../../../Makefile)
for the supported Go version, build tags and checks. Keep planning, explanation
and read-only reviews free of edits. For a review without an explicit target,
inspect the branch diff against its intended base, including uncommitted work.

## Choose guidance

Read only the linked local files that apply. Tell the user which skills fit
and why. Revisit the choice if the scope changes.

| When the task affects | Read |
| --- | --- |
| Go source clarity or style | [golang-code-style](../golang-code-style/SKILL.md) |
| Failure paths, cleanup or error reporting | [golang-error-handling](../golang-error-handling/SKILL.md) |
| Behaviour, regression coverage or failing tests | [golang-testing](../golang-testing/SKILL.md) |
| Goroutines, shared state, cancellation or shutdown | [golang-concurrency](../golang-concurrency/SKILL.md) |
| Untrusted input, credentials, file or network access | [golang-security](../golang-security/SKILL.md) |

## Work and verify

Trace inputs, resource ownership and failure paths before changing behaviour.
Reproduce bugs first where possible. Preserve existing contracts and follow
project conventions when they differ from the [local snapshots](SETUP.md).
State the planned checks before implementation.

For implementation and fixes, add focused coverage and check the result against
the request. In a review, repair confirmed in-scope problems unless the user
asked for findings only. Recheck fixes.

Follow the [contribution checks](../../../CONTRIBUTING.md#contributing).
Use installed tools and existing project pins. Report missing tools or skipped
checks. Summarise findings, changes, checks and results, and name the skills
that informed the work.
