---
name: golang-code-style
description: Write and review Go code for clarity and consistency in Mapbox TUI.
---

# Go style

Follow the [project exceptions](../../../docs/GO_STYLE.md#project-exceptions)
and run `gofmt` on changed Go files.

- Keep declarations close to their use. Use the zero value when it expresses
  the intended state. Preserve the distinction between nil and empty in JSON.
- Handle errors and early exits first so the usual path stays easy to follow.
  Keep nil checks ahead of dereferences and preserve short-circuit evaluation.
- Break long expressions around logical groups. Around 120 characters, look
  for a useful line break or a name that explains the condition.
- Use pointers when callers need shared identity or mutation. Check whether
  copying a value also copies a lock or leaves shared slices and maps.
- Explain decisions and constraints that a reader cannot infer from the code.
  Keep unrelated formatting changes out of the diff.

Adapted from [Samuel Berthe's Go skills](../go-stack/SETUP.md) under the [MIT licence](../LICENSE.samber).
