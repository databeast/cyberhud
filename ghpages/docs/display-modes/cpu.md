# CPU

Live per-core CPU load as a wall of bars, one per core, filling the panel. Each bar's length and color carry the core's load, so a glance across the wall shows how hard the machine is working.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/cpu/color-fast-240x240.gif" alt="color-fast-240x240 animation" width="240" height="240" style="width:min(100%,480px)">
  <figcaption>color-fast-240x240</figcaption>
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 cpu
```

## How It Works

The mode reads per-core time counters from `/proc/stat` once a second, in the background, and computes each core's busy fraction since the previous reading (non-idle time over total time; I/O wait counts as idle). Each value is therefore the average over the last second, independent of the panel's frame rate. The display redraws whenever a new reading arrives.

Utilization is a difference between two readings, so for the first second after the mode activates it shows "(no data)".

In `cores-bars`, every core gets a bar, and the rows divide the panel height evenly. Each bar carries an `N:pct%` label only when labels fit: the widest label must take no more than half the panel width, and every core must fit at the label's row height. Otherwise the labels are dropped and the bars run full width at a tighter pitch, so narrow and short panels still show every core. Only when even 3px rows cannot fit every core does the wall show as many cores as fit.

On non-Linux hosts there is no `/proc/stat` and the mode shows "(no data)".

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| style | string | Visual presentation style | | registered style name |
| font | string | Font selection | auto | registered font ID or auto |

Style names have the form `<capability>-<W>x<H>-<sub-style>`, where the sub-style is:

- **cores-bars** (default): one horizontal bar per core, stacked to fill the panel.
- **combined-gauge**: one arc gauge for overall CPU load (the average across all cores), labelled "CPU", centred on the panel.

A style name without a sub-style suffix (e.g. `color-fast-240x240`) uses the default sub-style. Leaving `style` empty lets the mode pick the best style for the panel.

Configure options via the CLI:

```sh
cyberhudctl display cpu style=<value> font=<value>
```

## CLI Examples

Activate the cpu mode on the main region:

```sh
cyberhudctl display set 0 cpu
```

Select the cores-bars sub-style explicitly on a 240×240 color panel:

```sh
cyberhudctl display cpu style=color-fast-240x240-cores-bars
```

Use a specific font for the core labels:

```sh
cyberhudctl display cpu font=ascii-5x7
```

Query current cpu mode settings:

```sh
cyberhudctl display cpu
```

## Panel Compatibility

The cpu mode is non-interactive and works on every panel the system mode supports.

| Capability | Behavior |
|---|---|
| ColorFast / ColorSlow | Bars and labels colored by load: green at idle, amber at half load, red near saturation |
| GrayscaleFast / GrayscaleSlow | White bars on a dark track; bar length carries the load |
| MonoFast / MonoSlow | White bars; bar length carries the load |

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [System](system.md): host identity, uptime, and addresses
- [Load](load.md): processes straining the system right now
- [Thermal](thermal.md): CPU temperature
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/color-fast-800x480-combined-gauge_0001.png" alt="color-fast-800x480-combined-gauge 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-800x480-cores-bars_0001.png" alt="color-fast-800x480-cores-bars 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x800-combined-gauge_0001.png" alt="color-fast-480x800-combined-gauge 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x800-cores-bars_0001.png" alt="color-fast-480x800-cores-bars 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x320-combined-gauge_0001.png" alt="color-fast-480x320-combined-gauge 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x320-cores-bars_0001.png" alt="color-fast-480x320-cores-bars 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x480-combined-gauge_0001.png" alt="color-fast-320x480-combined-gauge 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x480-cores-bars_0001.png" alt="color-fast-320x480-cores-bars 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x240-combined-gauge_0001.png" alt="color-fast-320x240-combined-gauge 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x240-cores-bars_0001.png" alt="color-fast-320x240-cores-bars 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x320-combined-gauge_0001.png" alt="color-fast-240x320-combined-gauge 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x320-cores-bars_0001.png" alt="color-fast-240x320-cores-bars 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x240-combined-gauge_0001.png" alt="color-fast-240x240-combined-gauge 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x240-cores-bars_0001.png" alt="color-fast-240x240-cores-bars 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x135-combined-gauge_0001.png" alt="color-fast-240x135-combined-gauge 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x135-cores-bars_0001.png" alt="color-fast-240x135-cores-bars 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-135x240-combined-gauge_0001.png" alt="color-fast-135x240-combined-gauge 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-135x240-cores-bars_0001.png" alt="color-fast-135x240-cores-bars 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x128-combined-gauge_0001.png" alt="color-fast-160x128-combined-gauge 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x128-cores-bars_0001.png" alt="color-fast-160x128-cores-bars 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x160-combined-gauge_0001.png" alt="color-fast-128x160-combined-gauge 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x160-cores-bars_0001.png" alt="color-fast-128x160-cores-bars 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x128-combined-gauge_0001.png" alt="color-fast-128x128-combined-gauge 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x128-cores-bars_0001.png" alt="color-fast-128x128-cores-bars 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x80-combined-gauge_0001.png" alt="color-fast-160x80-combined-gauge 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x80-cores-bars_0001.png" alt="color-fast-160x80-cores-bars 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-80x160-combined-gauge_0001.png" alt="color-fast-80x160-combined-gauge 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-80x160-cores-bars_0001.png" alt="color-fast-80x160-cores-bars 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-13x9-combined-gauge_0001.png" alt="color-fast-13x9-combined-gauge 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-13x9-cores-bars_0001.png" alt="color-fast-13x9-cores-bars 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-fast-13x9_0001.png" alt="color-fast-13x9 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/color-slow-800x480-combined-gauge_0001.png" alt="color-slow-800x480-combined-gauge 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-800x480-cores-bars_0001.png" alt="color-slow-800x480-cores-bars 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x800-combined-gauge_0001.png" alt="color-slow-480x800-combined-gauge 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x800-cores-bars_0001.png" alt="color-slow-480x800-cores-bars 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x320-combined-gauge_0001.png" alt="color-slow-480x320-combined-gauge 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x320-cores-bars_0001.png" alt="color-slow-480x320-cores-bars 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x480-combined-gauge_0001.png" alt="color-slow-320x480-combined-gauge 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x480-cores-bars_0001.png" alt="color-slow-320x480-cores-bars 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-400x300-combined-gauge_0001.png" alt="color-slow-400x300-combined-gauge 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-400x300-cores-bars_0001.png" alt="color-slow-400x300-cores-bars 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-300x400-combined-gauge_0001.png" alt="color-slow-300x400-combined-gauge 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-300x400-cores-bars_0001.png" alt="color-slow-300x400-cores-bars 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x240-combined-gauge_0001.png" alt="color-slow-320x240-combined-gauge 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x240-cores-bars_0001.png" alt="color-slow-320x240-cores-bars 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x320-combined-gauge_0001.png" alt="color-slow-240x320-combined-gauge 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x320-cores-bars_0001.png" alt="color-slow-240x320-cores-bars 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x240-combined-gauge_0001.png" alt="color-slow-240x240-combined-gauge 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x240-cores-bars_0001.png" alt="color-slow-240x240-cores-bars 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-264x176-combined-gauge_0001.png" alt="color-slow-264x176-combined-gauge 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-264x176-cores-bars_0001.png" alt="color-slow-264x176-cores-bars 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-176x264-combined-gauge_0001.png" alt="color-slow-176x264-combined-gauge 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-176x264-cores-bars_0001.png" alt="color-slow-176x264-cores-bars 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-200x200-combined-gauge_0001.png" alt="color-slow-200x200-combined-gauge 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-200x200-cores-bars_0001.png" alt="color-slow-200x200-cores-bars 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-296x128-combined-gauge_0001.png" alt="color-slow-296x128-combined-gauge 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-296x128-cores-bars_0001.png" alt="color-slow-296x128-cores-bars 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x296-combined-gauge_0001.png" alt="color-slow-128x296-combined-gauge 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x296-cores-bars_0001.png" alt="color-slow-128x296-cores-bars 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x135-combined-gauge_0001.png" alt="color-slow-240x135-combined-gauge 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x135-cores-bars_0001.png" alt="color-slow-240x135-cores-bars 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-135x240-combined-gauge_0001.png" alt="color-slow-135x240-combined-gauge 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-135x240-cores-bars_0001.png" alt="color-slow-135x240-cores-bars 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-250x122-combined-gauge_0001.png" alt="color-slow-250x122-combined-gauge 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-250x122-cores-bars_0001.png" alt="color-slow-250x122-cores-bars 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-122x250-combined-gauge_0001.png" alt="color-slow-122x250-combined-gauge 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-122x250-cores-bars_0001.png" alt="color-slow-122x250-cores-bars 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-212x104-combined-gauge_0001.png" alt="color-slow-212x104-combined-gauge 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-212x104-cores-bars_0001.png" alt="color-slow-212x104-cores-bars 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-104x212-combined-gauge_0001.png" alt="color-slow-104x212-combined-gauge 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-104x212-cores-bars_0001.png" alt="color-slow-104x212-cores-bars 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x128-combined-gauge_0001.png" alt="color-slow-160x128-combined-gauge 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x128-cores-bars_0001.png" alt="color-slow-160x128-cores-bars 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x160-combined-gauge_0001.png" alt="color-slow-128x160-combined-gauge 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x160-cores-bars_0001.png" alt="color-slow-128x160-cores-bars 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x128-combined-gauge_0001.png" alt="color-slow-128x128-combined-gauge 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x128-cores-bars_0001.png" alt="color-slow-128x128-cores-bars 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x80-combined-gauge_0001.png" alt="color-slow-160x80-combined-gauge 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x80-cores-bars_0001.png" alt="color-slow-160x80-cores-bars 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-80x160-combined-gauge_0001.png" alt="color-slow-80x160-combined-gauge 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-80x160-cores-bars_0001.png" alt="color-slow-80x160-cores-bars 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x64-combined-gauge_0001.png" alt="color-slow-128x64-combined-gauge 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x64-cores-bars_0001.png" alt="color-slow-128x64-cores-bars 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-64x128-combined-gauge_0001.png" alt="color-slow-64x128-combined-gauge 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-64x128-cores-bars_0001.png" alt="color-slow-64x128-cores-bars 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x32-combined-gauge_0001.png" alt="color-slow-128x32-combined-gauge 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x32-cores-bars_0001.png" alt="color-slow-128x32-cores-bars 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-32x128-combined-gauge_0001.png" alt="color-slow-32x128-combined-gauge 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-32x128-cores-bars_0001.png" alt="color-slow-32x128-cores-bars 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/grayscale-fast-800x480-combined-gauge_0001.png" alt="grayscale-fast-800x480-combined-gauge 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-800x480-cores-bars_0001.png" alt="grayscale-fast-800x480-cores-bars 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x800-combined-gauge_0001.png" alt="grayscale-fast-480x800-combined-gauge 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x800-cores-bars_0001.png" alt="grayscale-fast-480x800-cores-bars 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x320-combined-gauge_0001.png" alt="grayscale-fast-480x320-combined-gauge 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x320-cores-bars_0001.png" alt="grayscale-fast-480x320-cores-bars 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x480-combined-gauge_0001.png" alt="grayscale-fast-320x480-combined-gauge 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x480-cores-bars_0001.png" alt="grayscale-fast-320x480-cores-bars 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x240-combined-gauge_0001.png" alt="grayscale-fast-320x240-combined-gauge 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x240-cores-bars_0001.png" alt="grayscale-fast-320x240-cores-bars 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x320-combined-gauge_0001.png" alt="grayscale-fast-240x320-combined-gauge 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x320-cores-bars_0001.png" alt="grayscale-fast-240x320-cores-bars 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x240-combined-gauge_0001.png" alt="grayscale-fast-240x240-combined-gauge 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x240-cores-bars_0001.png" alt="grayscale-fast-240x240-cores-bars 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x135-combined-gauge_0001.png" alt="grayscale-fast-240x135-combined-gauge 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x135-cores-bars_0001.png" alt="grayscale-fast-240x135-cores-bars 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-135x240-combined-gauge_0001.png" alt="grayscale-fast-135x240-combined-gauge 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-135x240-cores-bars_0001.png" alt="grayscale-fast-135x240-cores-bars 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x128-combined-gauge_0001.png" alt="grayscale-fast-160x128-combined-gauge 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x128-cores-bars_0001.png" alt="grayscale-fast-160x128-cores-bars 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x160-combined-gauge_0001.png" alt="grayscale-fast-128x160-combined-gauge 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x160-cores-bars_0001.png" alt="grayscale-fast-128x160-cores-bars 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x128-combined-gauge_0001.png" alt="grayscale-fast-128x128-combined-gauge 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x128-cores-bars_0001.png" alt="grayscale-fast-128x128-cores-bars 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x80-combined-gauge_0001.png" alt="grayscale-fast-160x80-combined-gauge 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x80-cores-bars_0001.png" alt="grayscale-fast-160x80-cores-bars 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-80x160-combined-gauge_0001.png" alt="grayscale-fast-80x160-combined-gauge 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-80x160-cores-bars_0001.png" alt="grayscale-fast-80x160-cores-bars 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x64-combined-gauge_0001.png" alt="grayscale-fast-128x64-combined-gauge 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x64-cores-bars_0001.png" alt="grayscale-fast-128x64-cores-bars 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-16x8-combined-gauge_0001.png" alt="grayscale-fast-16x8-combined-gauge 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-16x8-cores-bars_0001.png" alt="grayscale-fast-16x8-cores-bars 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-16x8_0001.png" alt="grayscale-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-15x7-combined-gauge_0001.png" alt="grayscale-fast-15x7-combined-gauge 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-15x7-cores-bars_0001.png" alt="grayscale-fast-15x7-cores-bars 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-fast-15x7_0001.png" alt="grayscale-fast-15x7 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/grayscale-slow-800x480-combined-gauge_0001.png" alt="grayscale-slow-800x480-combined-gauge 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-800x480-cores-bars_0001.png" alt="grayscale-slow-800x480-cores-bars 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x800-combined-gauge_0001.png" alt="grayscale-slow-480x800-combined-gauge 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x800-cores-bars_0001.png" alt="grayscale-slow-480x800-cores-bars 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x320-combined-gauge_0001.png" alt="grayscale-slow-480x320-combined-gauge 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x320-cores-bars_0001.png" alt="grayscale-slow-480x320-cores-bars 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x480-combined-gauge_0001.png" alt="grayscale-slow-320x480-combined-gauge 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x480-cores-bars_0001.png" alt="grayscale-slow-320x480-cores-bars 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-400x300-combined-gauge_0001.png" alt="grayscale-slow-400x300-combined-gauge 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-400x300-cores-bars_0001.png" alt="grayscale-slow-400x300-cores-bars 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-300x400-combined-gauge_0001.png" alt="grayscale-slow-300x400-combined-gauge 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-300x400-cores-bars_0001.png" alt="grayscale-slow-300x400-cores-bars 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x240-combined-gauge_0001.png" alt="grayscale-slow-320x240-combined-gauge 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x240-cores-bars_0001.png" alt="grayscale-slow-320x240-cores-bars 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x320-combined-gauge_0001.png" alt="grayscale-slow-240x320-combined-gauge 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x320-cores-bars_0001.png" alt="grayscale-slow-240x320-cores-bars 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x240-combined-gauge_0001.png" alt="grayscale-slow-240x240-combined-gauge 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x240-cores-bars_0001.png" alt="grayscale-slow-240x240-cores-bars 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-264x176-combined-gauge_0001.png" alt="grayscale-slow-264x176-combined-gauge 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-264x176-cores-bars_0001.png" alt="grayscale-slow-264x176-cores-bars 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-176x264-combined-gauge_0001.png" alt="grayscale-slow-176x264-combined-gauge 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-176x264-cores-bars_0001.png" alt="grayscale-slow-176x264-cores-bars 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-200x200-combined-gauge_0001.png" alt="grayscale-slow-200x200-combined-gauge 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-200x200-cores-bars_0001.png" alt="grayscale-slow-200x200-cores-bars 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x296-combined-gauge_0001.png" alt="grayscale-slow-128x296-combined-gauge 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x296-cores-bars_0001.png" alt="grayscale-slow-128x296-cores-bars 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x135-combined-gauge_0001.png" alt="grayscale-slow-240x135-combined-gauge 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x135-cores-bars_0001.png" alt="grayscale-slow-240x135-cores-bars 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-135x240-combined-gauge_0001.png" alt="grayscale-slow-135x240-combined-gauge 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-135x240-cores-bars_0001.png" alt="grayscale-slow-135x240-cores-bars 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-250x122-combined-gauge_0001.png" alt="grayscale-slow-250x122-combined-gauge 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-250x122-cores-bars_0001.png" alt="grayscale-slow-250x122-cores-bars 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-122x250-combined-gauge_0001.png" alt="grayscale-slow-122x250-combined-gauge 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-122x250-cores-bars_0001.png" alt="grayscale-slow-122x250-cores-bars 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-212x104-combined-gauge_0001.png" alt="grayscale-slow-212x104-combined-gauge 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-212x104-cores-bars_0001.png" alt="grayscale-slow-212x104-cores-bars 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-104x212-combined-gauge_0001.png" alt="grayscale-slow-104x212-combined-gauge 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-104x212-cores-bars_0001.png" alt="grayscale-slow-104x212-cores-bars 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x128-combined-gauge_0001.png" alt="grayscale-slow-160x128-combined-gauge 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x128-cores-bars_0001.png" alt="grayscale-slow-160x128-cores-bars 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x160-combined-gauge_0001.png" alt="grayscale-slow-128x160-combined-gauge 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x160-cores-bars_0001.png" alt="grayscale-slow-128x160-cores-bars 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x128-combined-gauge_0001.png" alt="grayscale-slow-128x128-combined-gauge 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x128-cores-bars_0001.png" alt="grayscale-slow-128x128-cores-bars 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x80-combined-gauge_0001.png" alt="grayscale-slow-160x80-combined-gauge 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x80-cores-bars_0001.png" alt="grayscale-slow-160x80-cores-bars 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-80x160-combined-gauge_0001.png" alt="grayscale-slow-80x160-combined-gauge 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-80x160-cores-bars_0001.png" alt="grayscale-slow-80x160-cores-bars 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x64-combined-gauge_0001.png" alt="grayscale-slow-128x64-combined-gauge 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x64-cores-bars_0001.png" alt="grayscale-slow-128x64-cores-bars 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-64x128-combined-gauge_0001.png" alt="grayscale-slow-64x128-combined-gauge 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-64x128-cores-bars_0001.png" alt="grayscale-slow-64x128-cores-bars 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x32-combined-gauge_0001.png" alt="grayscale-slow-128x32-combined-gauge 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x32-cores-bars_0001.png" alt="grayscale-slow-128x32-cores-bars 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-32x128-combined-gauge_0001.png" alt="grayscale-slow-32x128-combined-gauge 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-32x128-cores-bars_0001.png" alt="grayscale-slow-32x128-cores-bars 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/mono-fast-400x240-combined-gauge_0001.png" alt="mono-fast-400x240-combined-gauge 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-400x240-cores-bars_0001.png" alt="mono-fast-400x240-cores-bars 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-400x240_0001.png" alt="mono-fast-400x240 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-168x144-combined-gauge_0001.png" alt="mono-fast-168x144-combined-gauge 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-168x144-cores-bars_0001.png" alt="mono-fast-168x144-cores-bars 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-168x144_0001.png" alt="mono-fast-168x144 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x64-combined-gauge_0001.png" alt="mono-fast-128x64-combined-gauge 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x64-cores-bars_0001.png" alt="mono-fast-128x64-cores-bars 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-64x128-combined-gauge_0001.png" alt="mono-fast-64x128-combined-gauge 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-64x128-cores-bars_0001.png" alt="mono-fast-64x128-cores-bars 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x32-combined-gauge_0001.png" alt="mono-fast-128x32-combined-gauge 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x32-cores-bars_0001.png" alt="mono-fast-128x32-cores-bars 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-32x128-combined-gauge_0001.png" alt="mono-fast-32x128-combined-gauge 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-32x128-cores-bars_0001.png" alt="mono-fast-32x128-cores-bars 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cpu/mono-slow-800x480-combined-gauge_0001.png" alt="mono-slow-800x480-combined-gauge 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-800x480-cores-bars_0001.png" alt="mono-slow-800x480-cores-bars 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-480x320-combined-gauge_0001.png" alt="mono-slow-480x320-combined-gauge 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-480x320-cores-bars_0001.png" alt="mono-slow-480x320-cores-bars 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x480-combined-gauge_0001.png" alt="mono-slow-320x480-combined-gauge 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x480-cores-bars_0001.png" alt="mono-slow-320x480-cores-bars 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x240-combined-gauge_0001.png" alt="mono-slow-320x240-combined-gauge 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x240-cores-bars_0001.png" alt="mono-slow-320x240-cores-bars 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x320-combined-gauge_0001.png" alt="mono-slow-240x320-combined-gauge 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x320-cores-bars_0001.png" alt="mono-slow-240x320-cores-bars 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x240-combined-gauge_0001.png" alt="mono-slow-240x240-combined-gauge 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x240-cores-bars_0001.png" alt="mono-slow-240x240-cores-bars 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x135-combined-gauge_0001.png" alt="mono-slow-240x135-combined-gauge 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x135-cores-bars_0001.png" alt="mono-slow-240x135-cores-bars 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-135x240-combined-gauge_0001.png" alt="mono-slow-135x240-combined-gauge 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-135x240-cores-bars_0001.png" alt="mono-slow-135x240-cores-bars 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x128-combined-gauge_0001.png" alt="mono-slow-160x128-combined-gauge 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x128-cores-bars_0001.png" alt="mono-slow-160x128-cores-bars 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x160-combined-gauge_0001.png" alt="mono-slow-128x160-combined-gauge 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x160-cores-bars_0001.png" alt="mono-slow-128x160-cores-bars 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x128-combined-gauge_0001.png" alt="mono-slow-128x128-combined-gauge 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x128-cores-bars_0001.png" alt="mono-slow-128x128-cores-bars 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x80-combined-gauge_0001.png" alt="mono-slow-160x80-combined-gauge 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x80-cores-bars_0001.png" alt="mono-slow-160x80-cores-bars 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-80x160-combined-gauge_0001.png" alt="mono-slow-80x160-combined-gauge 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-80x160-cores-bars_0001.png" alt="mono-slow-80x160-cores-bars 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-64x128-combined-gauge_0001.png" alt="mono-slow-64x128-combined-gauge 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-64x128-cores-bars_0001.png" alt="mono-slow-64x128-cores-bars 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x32-combined-gauge_0001.png" alt="mono-slow-128x32-combined-gauge 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x32-cores-bars_0001.png" alt="mono-slow-128x32-cores-bars 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-32x128-combined-gauge_0001.png" alt="mono-slow-32x128-combined-gauge 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-32x128-cores-bars_0001.png" alt="mono-slow-32x128-cores-bars 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/cpu/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->


