# Test Fonts

A diagnostic utility mode that steps through the panel's font tiers, rendering a sample in each tier's face. Use it to verify font rendering and see which face each tier resolves to on your panel.

## Quick Start

```sh
cyberhudctl display set 0 testfonts
```

## How It Works

The test fonts mode steps through the font tiers of the panel's font catalog. Each page shows:

- **A header** in yellow with the ID of the active tier's font face.
- **One row per tier** that fits the panel, each with the tier's name (cut to five characters) and a short sample in that tier's spleen face: `ABC` for faces 20 pixels tall or more, `abc` for 12 pixels or more, `Aa` for smaller ones. The sample is cut to fit the panel width.

The active tier's row is yellow. The other rows cycle through four color phases of 2 seconds each:

1. **White**
2. **Blue**
3. **Green**
4. **Red**

Each tier is displayed for 8 seconds, one full color cycle, and then the mode advances to the next tier. It loops back to the first tier after the last.

The color cycling helps verify that glyphs render cleanly against a dark background in each color channel, making it easy to spot rendering artifacts or misaligned pixels.

## Options

This mode has no configurable options.

## Panel Compatibility

The test fonts mode advertises no actions. Works on all panels. Useful for verifying font rendering on any display type.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Test Pattern](testpattern.md) — fixed diagnostic pattern for validating screen configuration
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testfonts/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/testfonts/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/testfonts/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





