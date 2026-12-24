# STEMMA

Lists detected STEMMA QT / QWIIC devices on the I2C bus. Shows device addresses, bus assignments, and presence status with periodic re-scanning.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/stemma/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 stemma
```

## How It Works

The stemma mode renders a list of I2C devices detected on configured STEMMA QT / QWIIC buses, showing each device as a row with a presence icon (green check for present, red error for absent), bus name, hexadecimal address, and a human-readable device name from a built-in lookup table of common Adafruit and SparkFun peripherals. The rows are arranged vertically in list order, with the number of visible rows adapting to the panel's available height.

The display updates on a fixed interval driven by the background scanner goroutine, which rescans all configured I2C buses periodically (interval set at daemon startup via scanner configuration). Each scan queries every known address on each bus and updates the presence flag for each device. A change in any device's presence state changes the next frame, which is then sent to the panel; an unchanged frame is not sent again.

The data source is the Linux I2C subsystem accessed via direct bus reads on the configured bus paths. When no I2C devices are detected, the mode displays a placeholder message. When the scanner is nil (no I2C hardware available or not yet initialized), the mode gracefully returns a valid view with zero data items. Unrecognized device addresses are labeled "unknown" in the device name column.

The `substyle` option picks the visual presentation. Empty (the default) picks one for each region:

- **Device list** (the plain per-panel styles, such as `mono-slow-128x64`) — displays each detected device as a separate row with a presence icon, bus assignment, hex address, and device name. Rows are color-coded green (present) or red (absent). The number of visible rows adapts to the panel's available vertical space.
- **compact** (`substyle=compact`, styles on the 128x32 and 128x64 panels) — show a single summary line with the count of present devices out of total detected (e.g., "3/5 present"). Useful for narrow panels or when a quick glance is all you need.

!!! tip
    Use this mode to verify hardware connections before switching to a mode that depends on a specific I2C peripheral.

## Options

--8<-- "_generated/options/stemma.md"

Configure options via the CLI:

```sh
cyberhudctl display stemma substyle=<value>
```

### Style Variants

- **Device list** (every panel style such as `mono-slow-128x64`) — displays each detected device as a separate row with a presence icon, bus assignment, hex address, and device name. Rows are color-coded green (present) or red (absent). The number of visible rows adapts to the panel's available vertical space.
- **compact** (`substyle=compact`, styles on the 128x32 and 128x64 panels) — show a single summary line with the count of present devices out of total detected (e.g. `3/5 present`). Useful for narrow panels or when a quick glance is all you need.
- **Panel styles** — every supported panel has its own style, named `<capability>-<W>x<H>` (for example `mono-slow-128x64` or `color-fast-240x240`). Leave `substyle` empty and each region gets the one that fits it.

## CLI Examples

Activate the stemma mode on the main region:

```sh
cyberhudctl display set 0 stemma
```

Query the current stemma settings:

```sh
cyberhudctl display stemma
```

Switch to compact summary layout:

```sh
cyberhudctl display stemma substyle=compact
```

Switch back to the full device list:

```sh
cyberhudctl display stemma substyle=
```

## Panel Compatibility

The stemma mode works on all panels. It does not require input controls. On monochrome and grayscale panels, rows render in the native foreground color and the status icon carries presence. Every font tier up to the style's maximum is tried, and the largest at which every row fits is used. A row that is too wide gives up its bus label, then its address, then shortens its name before anything is clipped. The mode has no animation; the display changes only when a scan changes the device list.

## Actions

The stemma mode advertises one action. Bind it to a panel input as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Next style | `next_style` | Switch to the next sub-style |
| Previous style | `prev_style` | Switch to the previous sub-style |

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Dashboard](dashboard.md) — consolidated status overview including STEMMA device summary
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-400x300_0001.png" alt="color-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-300x400_0001.png" alt="color-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-264x176_0001.png" alt="color-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-176x264_0001.png" alt="color-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-200x200_0001.png" alt="color-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-296x128_0001.png" alt="color-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x296_0001.png" alt="color-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-250x122_0001.png" alt="color-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-122x250_0001.png" alt="color-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-212x104_0001.png" alt="color-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-104x212_0001.png" alt="color-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x64-compact_0001.png" alt="color-fast-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x64_0001.png" alt="color-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-64x128_0001.png" alt="color-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x32-compact_0001.png" alt="color-fast-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-128x32_0001.png" alt="color-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-fast-32x128_0001.png" alt="color-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x64-compact_0001.png" alt="color-slow-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x32-compact_0001.png" alt="color-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-400x300_0001.png" alt="grayscale-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-300x400_0001.png" alt="grayscale-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-264x176_0001.png" alt="grayscale-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-176x264_0001.png" alt="grayscale-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-200x200_0001.png" alt="grayscale-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-296x128_0001.png" alt="grayscale-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x296_0001.png" alt="grayscale-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-250x122_0001.png" alt="grayscale-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-122x250_0001.png" alt="grayscale-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-212x104_0001.png" alt="grayscale-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-104x212_0001.png" alt="grayscale-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x64-compact_0001.png" alt="grayscale-fast-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-64x128_0001.png" alt="grayscale-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x32-compact_0001.png" alt="grayscale-fast-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-128x32_0001.png" alt="grayscale-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-fast-32x128_0001.png" alt="grayscale-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x64-compact_0001.png" alt="grayscale-slow-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x32-compact_0001.png" alt="grayscale-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/mono-fast-800x480_0001.png" alt="mono-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-480x800_0001.png" alt="mono-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-480x320_0001.png" alt="mono-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-320x480_0001.png" alt="mono-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-400x300_0001.png" alt="mono-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-300x400_0001.png" alt="mono-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-320x240_0001.png" alt="mono-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-240x320_0001.png" alt="mono-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-240x240_0001.png" alt="mono-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-264x176_0001.png" alt="mono-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-176x264_0001.png" alt="mono-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-200x200_0001.png" alt="mono-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-296x128_0001.png" alt="mono-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x296_0001.png" alt="mono-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-240x135_0001.png" alt="mono-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-135x240_0001.png" alt="mono-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-250x122_0001.png" alt="mono-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-122x250_0001.png" alt="mono-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-212x104_0001.png" alt="mono-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-104x212_0001.png" alt="mono-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-160x128_0001.png" alt="mono-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x160_0001.png" alt="mono-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-160x80_0001.png" alt="mono-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-80x160_0001.png" alt="mono-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x64-compact_0001.png" alt="mono-fast-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x32-compact_0001.png" alt="mono-fast-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/stemma/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-480x800_0001.png" alt="mono-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-400x300_0001.png" alt="mono-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-300x400_0001.png" alt="mono-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-264x176_0001.png" alt="mono-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-176x264_0001.png" alt="mono-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-200x200_0001.png" alt="mono-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-296x128_0001.png" alt="mono-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x296_0001.png" alt="mono-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-250x122_0001.png" alt="mono-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-122x250_0001.png" alt="mono-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-212x104_0001.png" alt="mono-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-104x212_0001.png" alt="mono-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x64-compact_0001.png" alt="mono-slow-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x64_0001.png" alt="mono-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x32-compact_0001.png" alt="mono-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/stemma/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->



















