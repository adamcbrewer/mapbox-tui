# Mapbox TUI

## Checks

Follow the [contribution checks](CONTRIBUTING.md#contributing). For viewer
changes, see the [terminal requirements](docs/DEVELOPMENT.md#local-workflow).

For this agent environment only, prefix Go/Make commands with `mise exec go@1.27.1 --`.
Public documentation examples use plain `go` and `make` commands with version requirements stated in prose.

## Pull requests

For issue work, include the issue number in the branch name and at the end of
the [PR title](CONTRIBUTING.md#pull-request-titles) as `(#10)`.
Resolve review threads after addressing the feedback, passing relevant checks
and pushing the fixes.

## Go skills

Before working on any part of the codebase, load each skill that applies.
Load both when the work covers both areas.

- Load [golang-security](.agents/skills/golang-security/SKILL.md) for untrusted
  input, credentials, private location data, file access or network requests.
- Load [golang-concurrency](.agents/skills/golang-concurrency/SKILL.md) for
  background work, goroutines, channels, shared state, cancellation or shutdown.

## Read when relevant

- For Go changes, follow the [project conventions](docs/GO_STYLE.md).
- Workspace lifecycle, selection, playback and scene changes: [architecture](docs/ARCHITECTURE.md#shared-model-and-rendering).
- CLI/MCP contract changes: [usage](docs/USAGE.md), [agent usage](docs/AGENT_USAGE.md) and [tool schemas](shared/tools.json).
