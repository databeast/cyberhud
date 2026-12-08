# Pager

The pager mode tails a configured data source (file, named pipe, or Unix domain socket) and presents its text content on the display surface. It adapts its presentation strategy to the display hardware: fast displays (OLED, TFT) receive smooth pixel-by-pixel upward scrolling at approximately 30 fps, while slow-refresh displays use full-page transitions with fade-out/fade-in animation timed to a configurable reading cadence.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/pager/color-fast-480x800-smooth.gif" alt="color-fast-480x800-smooth animation" width="480" height="800" style="width:min(100%,960px)">
  <figcaption>color-fast-480x800-smooth</figcaption>
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 pager
cyberhudctl display pager source=/var/log/syslog
```

## How It Works

The pager mode manages a background reader goroutine that tails the configured source path, splitting incoming data on newlines into a thread-safe ring buffer. The rendering strategy is selected automatically based on the panel's surface classification:

- **Fast displays** (OLED, TFT): The presentation is chosen by style. Each fast panel size has three sub-styles:
    - `<capability>-<W>x<H>` (the default) scrolls lines upward at `scroll_speed` pixels per second, speeding up when the buffer exceeds visible capacity.
    - `<capability>-<W>x<H>-typer` reveals incoming text at `type_speed` characters per second, including incomplete lines, wrapping long lines and scrolling up a row when the screen fills.
    - `<capability>-<W>x<H>-smooth` scrolls with eased acceleration and fades lines in and out at the top and bottom edges.

    Unread input can be discarded if it exceeds the buffer capacity.
- **Slow displays** (MonoSlow, GrayscaleSlow, ColorSlow): Page transitions display one screenful of new lines at a time, advancing with a fade-out/fade-in animation. The current page stays visible when there are no unread lines. Reading cadence is derived from visible row count and `line_time_ms`, with `max_wait_s` as an upper bound before partial pages are shown. If unread lines exceed the buffer capacity, the oldest are discarded.

When the source is empty or unset, the mode displays a neutral status message indicating no data source is configured.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `source` | string | Absolute path to file, pipe, or Unix domain socket to tail for incoming text data | | any valid string (absolute filesystem path) |
| `scroll_speed` | int | Pixels per second for smooth scroll on fast displays controlling upward text flow velocity | 60 | any valid int (1–1000) |
| `type_speed` | int | Characters per second revealed by typer on fast displays | 30 | any valid int (1–1000) |
| `max_lines` | int | Maximum buffered lines in the ring buffer limiting how much scrollback the mode retains | 24 | any valid int (1–1000) |
| `scan_ms` | int | Reconnect interval in milliseconds controlling how often the mode retries a missing data source | 500 | any valid int (100–30000) |
| `font` | string | Font family identifier for text rendering, or empty string for automatic panel-fitted selection | | any valid string (font ID or empty for auto) |
| `fade_out_ms` | int | Fade-out duration in milliseconds for page transitions on slow-refresh displays | 300 | any valid int (0+) |
| `fade_in_ms` | int | Fade-in duration in milliseconds for page transitions on slow-refresh displays | 300 | any valid int (0+) |
| `line_time_ms` | int | Per-line reading time in milliseconds controlling page cadence pacing on slow displays | 1000 | any valid int (1+) |
| `max_wait_s` | int | Maximum wait seconds for a full page before showing a partial page on slow displays | 30 | any valid int (1+) |
| `style` | string | Visual style name controlling resolution-specific rendering, empty for automatic fitness selection | mono-slow-122x250 | any valid string (style names or empty for auto) |

## Policy Fields

| Field | Type | Range | Default | Description |
|-------|------|-------|---------|-------------|
| source | string | absolute path or empty | (empty) | Absolute path to file, pipe, or socket to tail |
| scroll_speed | int | [1, 1000] | 60 | Pixels per second for smooth scroll |
| type_speed | int | [1, 1000] | 30 | Characters per second for typer |
| max_lines | int | [1, 1000] | 24 | Maximum buffered lines in the ring buffer |
| scan_ms | int | [100, 30000] | 500 | Reconnect/retry interval in milliseconds |
| font | string | any | (empty) | Font family identifier; empty for auto-selection |
| style | string | any | (empty) | Visual style name; empty for default |
| fade_out_ms | int | >= 0 | 300 | Fade-out duration in ms for page transitions |
| fade_in_ms | int | >= 0 | 300 | Fade-in duration in ms for page transitions |
| line_time_ms | int | >= 1 | 1000 | Per-line reading time in ms for page cadence |
| max_wait_s | int | >= 1 | 30 | Max wait seconds for a full page before partial display |

## CLI Examples

Query the current policy values:

```sh
cyberhudctl display pager
```

Set the data source to tail a log file:

```sh
cyberhudctl display pager source=/var/log/syslog
```

Switch to the pager mode on a specific region:

```sh
cyberhudctl display set 0 pager
```

Configure scroll speed and buffer size:

```sh
cyberhudctl display pager scroll_speed=120 max_lines=48
```

Use the typewriter sub-style on a fast 128x64 display:

```sh
cyberhudctl display pager style=mono-fast-128x64-typer type_speed=30
```

Adjust page transition timing for slow displays:

```sh
cyberhudctl display pager fade_out_ms=500 fade_in_ms=500 line_time_ms=1500
```

Tail a named pipe with a fast reconnect interval:

```sh
cyberhudctl display pager source=/tmp/mydata.pipe scan_ms=200
```

## Panel Compatibility

The pager mode adapts its rendering strategy based on the panel's capability class. Fast displays use the scroll, typer, or smooth sub-style; slow displays use page transitions.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED (128×32, 128×64, 128×128) | Fully supported — scroll, typer, or smooth sub-style, automatic font fitting |
| MonoSlow | Slow-refresh monochrome (122×250, 176×264, 200×200, 296×128, 400×300) | Fully supported — page-transition mode with fade-out/fade-in animation timed to reading cadence |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320) | Fully supported — scroll, typer, or smooth sub-style with grayscale text rendering |
| GrayscaleSlow | Slow-refresh grayscale (122×250, 176×264, 200×200, 400×300) | Fully supported — page-transition mode, static rendering between transitions to avoid artifacts |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 240×320, 320×240, 320×480, 480×320) | Fully supported — scroll, typer, or smooth sub-style with monochrome text on color surface |
| ColorSlow | Slow-refresh color (122×250, 176×264, 200×200, 400×300) | Fully supported — page-transition mode with static frames between updates |

The pager is non-interactive and does not require buttons or joystick input. All panels are supported regardless of input controls or resolution — the font is automatically fitted to the available display area.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Serial](serial.md) — related mode that displays serial port data
- [Ticker](ticker.md) — scrolling text display from external data feeds
- [ZMQ](zmq.md) — ZeroMQ message stream display
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/color-fast-800x480-smooth_0001.png" alt="color-fast-800x480-smooth 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-800x480-typer_0001.png" alt="color-fast-800x480-typer 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x800-smooth_0001.png" alt="color-fast-480x800-smooth 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x800-typer_0001.png" alt="color-fast-480x800-typer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x320-smooth_0001.png" alt="color-fast-480x320-smooth 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x320-typer_0001.png" alt="color-fast-480x320-typer 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x480-smooth_0001.png" alt="color-fast-320x480-smooth 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x480-typer_0001.png" alt="color-fast-320x480-typer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x240-smooth_0001.png" alt="color-fast-320x240-smooth 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x240-typer_0001.png" alt="color-fast-320x240-typer 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x320-smooth_0001.png" alt="color-fast-240x320-smooth 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x320-typer_0001.png" alt="color-fast-240x320-typer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x240-smooth_0001.png" alt="color-fast-240x240-smooth 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x240-typer_0001.png" alt="color-fast-240x240-typer 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x135-smooth_0001.png" alt="color-fast-240x135-smooth 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x135-typer_0001.png" alt="color-fast-240x135-typer 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-135x240-smooth_0001.png" alt="color-fast-135x240-smooth 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-135x240-typer_0001.png" alt="color-fast-135x240-typer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x128-smooth_0001.png" alt="color-fast-160x128-smooth 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x128-typer_0001.png" alt="color-fast-160x128-typer 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x160-smooth_0001.png" alt="color-fast-128x160-smooth 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x160-typer_0001.png" alt="color-fast-128x160-typer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x128-smooth_0001.png" alt="color-fast-128x128-smooth 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x128-typer_0001.png" alt="color-fast-128x128-typer 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x80-smooth_0001.png" alt="color-fast-160x80-smooth 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x80-typer_0001.png" alt="color-fast-160x80-typer 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-80x160-smooth_0001.png" alt="color-fast-80x160-smooth 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-80x160-typer_0001.png" alt="color-fast-80x160-typer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/grayscale-fast-800x480-smooth_0001.png" alt="grayscale-fast-800x480-smooth 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-800x480-typer_0001.png" alt="grayscale-fast-800x480-typer 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x800-smooth_0001.png" alt="grayscale-fast-480x800-smooth 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x800-typer_0001.png" alt="grayscale-fast-480x800-typer 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x320-smooth_0001.png" alt="grayscale-fast-480x320-smooth 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x320-typer_0001.png" alt="grayscale-fast-480x320-typer 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x480-smooth_0001.png" alt="grayscale-fast-320x480-smooth 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x480-typer_0001.png" alt="grayscale-fast-320x480-typer 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x240-smooth_0001.png" alt="grayscale-fast-320x240-smooth 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x240-typer_0001.png" alt="grayscale-fast-320x240-typer 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x320-smooth_0001.png" alt="grayscale-fast-240x320-smooth 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x320-typer_0001.png" alt="grayscale-fast-240x320-typer 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x240-smooth_0001.png" alt="grayscale-fast-240x240-smooth 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x240-typer_0001.png" alt="grayscale-fast-240x240-typer 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x135-smooth_0001.png" alt="grayscale-fast-240x135-smooth 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x135-typer_0001.png" alt="grayscale-fast-240x135-typer 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-135x240-smooth_0001.png" alt="grayscale-fast-135x240-smooth 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-135x240-typer_0001.png" alt="grayscale-fast-135x240-typer 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x128-smooth_0001.png" alt="grayscale-fast-160x128-smooth 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x128-typer_0001.png" alt="grayscale-fast-160x128-typer 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x160-smooth_0001.png" alt="grayscale-fast-128x160-smooth 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x160-typer_0001.png" alt="grayscale-fast-128x160-typer 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x128-smooth_0001.png" alt="grayscale-fast-128x128-smooth 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x128-typer_0001.png" alt="grayscale-fast-128x128-typer 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x80-smooth_0001.png" alt="grayscale-fast-160x80-smooth 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x80-typer_0001.png" alt="grayscale-fast-160x80-typer 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-80x160-smooth_0001.png" alt="grayscale-fast-80x160-smooth 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-80x160-typer_0001.png" alt="grayscale-fast-80x160-typer 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/mono-fast-128x128-smooth_0001.png" alt="mono-fast-128x128-smooth 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x128-typer_0001.png" alt="mono-fast-128x128-typer 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x64-smooth_0001.png" alt="mono-fast-128x64-smooth 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x64-typer_0001.png" alt="mono-fast-128x64-typer 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-64x128-smooth_0001.png" alt="mono-fast-64x128-smooth 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-64x128-typer_0001.png" alt="mono-fast-64x128-typer 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x32-smooth_0001.png" alt="mono-fast-128x32-smooth 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x32-typer_0001.png" alt="mono-fast-128x32-typer 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-32x128-smooth_0001.png" alt="mono-fast-32x128-smooth 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-32x128-typer_0001.png" alt="mono-fast-32x128-typer 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/pager/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-480x800_0001.png" alt="mono-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-400x300_0001.png" alt="mono-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-300x400_0001.png" alt="mono-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-264x176_0001.png" alt="mono-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-176x264_0001.png" alt="mono-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-200x200_0001.png" alt="mono-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-296x128_0001.png" alt="mono-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-128x296_0001.png" alt="mono-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-250x122_0001.png" alt="mono-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-122x250_0001.png" alt="mono-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-212x104_0001.png" alt="mono-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/pager/mono-slow-104x212_0001.png" alt="mono-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





