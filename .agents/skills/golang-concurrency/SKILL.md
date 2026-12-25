---
name: golang-concurrency
description: Review Go worker lifetimes, channel ownership, shared state and cancellation in Mapbox TUI.
---

# Go concurrency

- Identify who starts each goroutine, what stops it and who waits for it.
  Trace success, early return, cancellation and shutdown.
- Bound concurrent work. Make blocking admission, sends, receives and I/O
  respond to cancellation where needed. A wait group waits for workers but
  cannot cancel them.
- Let the sender close a channel when consumers need an end signal. With
  several senders, wait for all of them before closing. Check what happens
  if the consumer stops reading early.
- Protect related state with the same lock. Avoid holding it across I/O or
  callbacks. Sending a struct can still share maps, slices and pointers.
  Copy mutable data or transfer ownership before another goroutine uses it.
- Test shutdown while work is blocked and run `make race`. Check worker exit
  separately because a clean race run cannot rule out leaked goroutines.

Adapted from [Samuel Berthe's Go skills](https://github.com/samber/cc-skills-golang/tree/8e899e20ff0cd4dc524af3993e4c62d8ee8c5717) under the [MIT licence](../LICENSE.samber).
