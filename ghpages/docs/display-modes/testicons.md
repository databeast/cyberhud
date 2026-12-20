# Test Icons

Cycles through all registered Material Symbols icons, displaying each one enlarged with its name label. Useful for verifying icon rendering, confirming that expected icons are registered, and previewing glyph appearance at display size.

## Quick Start

```sh
cyberhudctl display set 0 testicons
```

## How It Works

The test icons mode iterates through every icon registered in the CyberHUD icon catalog and displays them one at a time. Each icon is rendered enlarged in the center of the panel with its registered name shown as a text label beneath it. The display advances to the next icon automatically every 1 second, cycling continuously through the full set.

This makes it straightforward to:

- Confirm that a specific icon is registered and renders correctly
- Spot rendering artifacts at enlarged scale
- Identify icons by name for use in other modes or widget configuration

## Options

This mode has no configurable options.

## Panel Compatibility

Test icons advertises no actions. Works on all panels. Useful for verifying icon registration and rendering on any panel type.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Test Pattern](testpattern.md) — fixed diagnostic pattern for display validation
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testicons/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/testicons/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testicons/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





