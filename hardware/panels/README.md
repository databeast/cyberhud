# hardware/panels

Panel product registry and configuration.

- Each product lives in its own package under `hardware/panels/<product>/`.
- Product packages call `panels.Register(...)` in `init()`.
- `hardware/panels/all` imports all built-ins for daemon startup.
- `types.go` defines the panel types, and `resolve.go` (flag and config overrides), `pins.go` (pin names and reports), `orientation.go` and `connectors.go` provide runtime helpers used by `cyberhudd`.

