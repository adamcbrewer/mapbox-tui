---
name: golang-testing
description: Plan Go regression coverage, review tests and diagnose flaky checks in Mapbox TUI.
---

# Go tests

- For a bug, reproduce the failure with the smallest input that shows it.
  Assert the result a caller can observe, including error and output contracts.
- Use named table cases when the same check covers several inputs. Report the
  input, actual result and expected result. Mark helpers with `t.Helper()`.
- Use synthetic locations and offline fixtures. Give each test its own
  `t.TempDir()` and use `t.Cleanup` for resources. Use `httptest` for HTTP.
- Keep tests that change process state, such as environment variables, serial.
  Check for shared mutable fixtures before adding `t.Parallel()`.
- Synchronise on events instead of sleeping. Bound waits and check that workers
  exit after cancellation. Repeat flaky cases with caching disabled.
- Run focused tests first, then `make test` for integration tests, vet and
  validation. Use `make race` for shared state and `make interactions` for
  viewer changes. Limit fuzzing to one target with a finite time budget.

Adapted from [Samuel Berthe's Go skills](../go-stack/SETUP.md) under the [MIT licence](../LICENSE.samber).
