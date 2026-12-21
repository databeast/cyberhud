# hardware/driver

Hardware display driver registry and text/layout helpers.

- Driver packages live under `hardware/driver/<chipset>/`.
- Each driver package registers itself in `init()`.
- `hardware/driver/registry.go` holds the generic registry and config types.
- `hardware/driver` also holds the `DrawTarget` interface, orientation values and the shared 1-bit luminance helper (`Luminance`, `MonoThreshold`). Text hints live in `display/surface/textlayout` and the virtual display in `display/region`.

