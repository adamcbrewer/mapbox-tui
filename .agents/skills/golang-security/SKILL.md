---
name: golang-security
description: Review untrusted input, credentials, file access and network requests in Mapbox TUI.
---

# Go security

- Trace data from CLI arguments, MCP requests, imported files and remote
  responses to the operations they control. Check existing validation before
  reporting a problem. Describe the reachable behaviour and its impact.
- Check size limits before reading or allocating. Reject invalid coordinates
  and non-finite numbers where the format requires finite values. Treat
  terminal control characters in external labels as untrusted input.
- Respect the paths the caller may access. Where a directory boundary is
  required, account for symlinks and changes between checking and opening.
  Pass command arguments separately and avoid shell interpolation.
- Check destinations and redirects before sending credentials. Bound network
  waits and response sizes. Keep tokens, full request URLs and private routes
  out of diagnostics, fixtures and snapshots.
- Use synthetic data and local test servers to verify rejected inputs and
  redaction. Check returned errors as well as logs.

Adapted from [Samuel Berthe's Go skills](https://github.com/samber/cc-skills-golang/tree/8e899e20ff0cd4dc524af3993e4c62d8ee8c5717) under the [MIT licence](../LICENSE.samber).
