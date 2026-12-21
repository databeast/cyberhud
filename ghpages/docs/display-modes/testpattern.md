# Test Pattern

A fixed diagnostic pattern for validating screen configuration. Renders border alignment markers, color verification swatches, a text readability grid, widget layout guide lines, and an overlay showing the active TextHints values. The pattern is entirely static and deterministic.

## Quick Start

```sh
cyberhudctl display set 0 testpattern
```

## How It Works

The test pattern renders a fixed set of visual elements designed to verify that your panel's display configuration is correct. Each element targets a specific aspect of the rendering pipeline:

- **Border alignment** — A 1-pixel border with 4×4 corner markers confirms no pixels are clipped by offset or dimension misconfiguration.
- **Color fidelity** — Five color swatches (red, green, blue, white, black) confirm the panel renders in the expected color mode. A 1-bit panel shows only white and black.
- **Text readability** — Rows of A-Z and 0-9 at the configured glyph metrics let you confirm font rendering is correct.
- **Widget layout** — Dim grid lines at row height and glyph advance intervals show exactly where text rows and columns map to pixel positions.
- **Hint values** — A text overlay lists the panel's pixel width and height and the baseline font's glyph width, glyph height, glyph advance and row height, as `PW=`, `PH=`, `GW=`, `GH=`, `GA=` and `RH=` lines. Lines that do not fit the panel are left out.

The test pattern produces the same output for unchanged TextHints, making it ideal for studying at your own pace while tuning display parameters.

!!! tip
    Use the test pattern after adjusting panel dimensions or font settings to verify the changes took effect correctly. The deterministic output means any visual difference indicates a configuration change.

!!! info
    The corner markers and border are drawn at the exact pixel boundaries of the configured panel dimensions. If any edge appears cropped, your offset or size values need adjustment.

## Options

This mode has no configurable options.

## Panel Compatibility

The test pattern advertises no actions. Works on all panels. Useful for validating display configuration on any panel type.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Configuration: Schema Reference](../configuration/schema.md) — panel dimension overrides
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testpattern/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/testpattern/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testpattern/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





