# Go style

Run `gofmt` on changed Go files. Preserve CLI and MCP behaviour.

- Internal slices/maps may use their zero value, lazy allocation or `nil` to clear
  state. Initialise maps before writing. At JSON boundaries, preserve the existing
  empty-array versus nullable-field contract.
- Compact `XY{x, y}` literals are the established coordinate notation. Use keyed
  fields for identity references, lifecycle messages and other struct literals.
- Preserve test fixture bytes when wrapping long expressions.
- Keep expensive conditions lazy and protect dereferences with their existing nil
  guards when naming compound conditions.
