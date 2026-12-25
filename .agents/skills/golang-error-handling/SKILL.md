---
name: golang-error-handling
description: Design and review Go error contracts, cleanup and reporting in Mapbox TUI.
---

# Go errors

- Decide what the caller can do with a failure. Use a sentinel for a stable
  condition or a typed error when callers need details.
- Add context about the failed operation. Wrap with `%w` when callers should
  be able to inspect the cause. Use `errors.Is` or `errors.As` for matching.
- Keep credentials and private locations out of messages. Formatting a cause
  with `%v` still exposes its text. Check what reaches CLI and MCP callers.
- Return failures to the layer that can act on them. Avoid logging the same
  failure at every layer. Reserve panics for broken internal assumptions.
- Arrange cleanup after successful acquisition. Check flush and close errors
  when they can mean lost output. Preserve the original failure if cleanup
  also fails. Use `errors.Join` when both errors matter to callers.
- Test error identity, cancellation and any partial output or state left behind.

Adapted from [Samuel Berthe's Go skills](../go-stack/SETUP.md) under the [MIT licence](../LICENSE.samber).
