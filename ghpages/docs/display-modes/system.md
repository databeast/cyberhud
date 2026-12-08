# System

System information display showing host identity: hostname, OS architecture, uptime, and network addresses. Provides a quick overview of which machine the cyberHUD is attached to and whether it is reachable.

For live CPU load see [CPU](cpu.md); for the processes straining the system see [Load](load.md).

## Quick Start

```sh
cyberhudctl display set 0 system
```

## How It Works

The system mode gathers host information from the operating system and renders it as a multi-row text display showing hostname, OS architecture, uptime, and IP addresses. Each row is sized down from the default font tier until it fits the panel width, so values are never cut short with an ellipsis.

The display is static between cache-key evaluations. It redraws when the policy changes or the region refreshes.

The data sources are system APIs: `os.Hostname()` for the hostname, `runtime.GOOS/GOARCH` for OS info, `/proc/uptime` for uptime (Linux-only; shows "n/a" elsewhere), and `net.Interfaces()` for IP addresses of active non-loopback interfaces. When no IP addresses are available (no active network interfaces), the mode displays "IP: (none)" as a placeholder.

The `style` option selects a registered style. Style names have the form `<capability>-<W>x<H>-<variant>`, where the variant is:

- **default**: hostname, OS/architecture, uptime, and every active IP address as separate rows, with a health glyph in the corner. A balanced overview suitable for most panel sizes.
- **compact**: hostname and primary address only, as one dense line on short strips or a centred two-line block on larger panels.

A style name without a variant suffix (e.g. `color-fast-240x240`) picks default or compact from the panel size. Leaving `style` empty lets the mode pick the best style for the panel.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| style | string | Visual presentation style | | registered style name |
| font | string | Font selection | auto | registered font ID or auto |

Configure options via the CLI:

```sh
cyberhudctl display system style=<value> font=<value>
```

## CLI Examples

Activate the system mode on the main region:

```sh
cyberhudctl display set 0 system
```

Use the compact name-tag layout on a 240×240 color panel:

```sh
cyberhudctl display system style=color-fast-240x240-compact
```

Use a specific font for rendering:

```sh
cyberhudctl display system font=ascii-5x7
```

Reset font to automatic selection:

```sh
cyberhudctl display system font=auto
```

Query current system mode settings:

```sh
cyberhudctl display system
```

## Panel Compatibility

The system mode is non-interactive and works on all panels. No input controls are required. On monochrome panels, all rows render in the native foreground color and the health glyph alone carries the verdict. The selected style adapts its content density to fit the available display area.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED (128×32, 128×64, 128×128) | Fully supported: white text, health glyph |
| MonoSlow | Slow-refresh monochrome (122×250, 176×264, 200×200, 296×128, 400×300, 480×800, 800×480) | Fully supported: static info frame |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported |
| GrayscaleSlow | Slow-refresh grayscale (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported: accented hostname, health-tinted uptime |
| ColorSlow | Slow-refresh color (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported |

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [CPU](cpu.md): live per-core CPU load
- [Load](load.md): processes straining the system right now
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md): persistent configuration options
- [Dashboard](dashboard.md): consolidated status view that includes system health data
- [Cycle](cycle.md): auto-cycles through modes including system
<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/color-fast-800x480-compact_0001.png" alt="color-fast-800x480-compact 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-800x480-cores_0001.png" alt="color-fast-800x480-cores 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-800x480-default_0001.png" alt="color-fast-800x480-default 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-800x480-top_0001.png" alt="color-fast-800x480-top 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x800-compact_0001.png" alt="color-fast-480x800-compact 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x800-cores_0001.png" alt="color-fast-480x800-cores 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x800-default_0001.png" alt="color-fast-480x800-default 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x800-top_0001.png" alt="color-fast-480x800-top 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x320-compact_0001.png" alt="color-fast-480x320-compact 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x320-cores_0001.png" alt="color-fast-480x320-cores 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x320-default_0001.png" alt="color-fast-480x320-default 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x320-top_0001.png" alt="color-fast-480x320-top 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x480-compact_0001.png" alt="color-fast-320x480-compact 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x480-cores_0001.png" alt="color-fast-320x480-cores 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x480-default_0001.png" alt="color-fast-320x480-default 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x480-top_0001.png" alt="color-fast-320x480-top 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x240-compact_0001.png" alt="color-fast-320x240-compact 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x240-cores_0001.png" alt="color-fast-320x240-cores 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x240-default_0001.png" alt="color-fast-320x240-default 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x240-top_0001.png" alt="color-fast-320x240-top 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x320-compact_0001.png" alt="color-fast-240x320-compact 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x320-cores_0001.png" alt="color-fast-240x320-cores 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x320-default_0001.png" alt="color-fast-240x320-default 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x320-top_0001.png" alt="color-fast-240x320-top 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x240-compact_0001.png" alt="color-fast-240x240-compact 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x240-cores_0001.png" alt="color-fast-240x240-cores 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x240-default_0001.png" alt="color-fast-240x240-default 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x240-top_0001.png" alt="color-fast-240x240-top 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x135-compact_0001.png" alt="color-fast-240x135-compact 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x135-cores_0001.png" alt="color-fast-240x135-cores 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x135-default_0001.png" alt="color-fast-240x135-default 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x135-top_0001.png" alt="color-fast-240x135-top 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-135x240-compact_0001.png" alt="color-fast-135x240-compact 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-135x240-cores_0001.png" alt="color-fast-135x240-cores 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-135x240-default_0001.png" alt="color-fast-135x240-default 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-135x240-top_0001.png" alt="color-fast-135x240-top 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x128-compact_0001.png" alt="color-fast-160x128-compact 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x128-cores_0001.png" alt="color-fast-160x128-cores 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x128-default_0001.png" alt="color-fast-160x128-default 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x128-top_0001.png" alt="color-fast-160x128-top 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x160-compact_0001.png" alt="color-fast-128x160-compact 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x160-cores_0001.png" alt="color-fast-128x160-cores 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x160-default_0001.png" alt="color-fast-128x160-default 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x160-top_0001.png" alt="color-fast-128x160-top 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x128-compact_0001.png" alt="color-fast-128x128-compact 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x128-cores_0001.png" alt="color-fast-128x128-cores 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x128-default_0001.png" alt="color-fast-128x128-default 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x128-top_0001.png" alt="color-fast-128x128-top 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x80-compact_0001.png" alt="color-fast-160x80-compact 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x80-cores_0001.png" alt="color-fast-160x80-cores 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x80-default_0001.png" alt="color-fast-160x80-default 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x80-top_0001.png" alt="color-fast-160x80-top 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-80x160-compact_0001.png" alt="color-fast-80x160-compact 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-80x160-cores_0001.png" alt="color-fast-80x160-cores 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-80x160-default_0001.png" alt="color-fast-80x160-default 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-80x160-top_0001.png" alt="color-fast-80x160-top 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/color-slow-800x480-compact_0001.png" alt="color-slow-800x480-compact 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-800x480-cores_0001.png" alt="color-slow-800x480-cores 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-800x480-default_0001.png" alt="color-slow-800x480-default 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-800x480-top_0001.png" alt="color-slow-800x480-top 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x800-compact_0001.png" alt="color-slow-480x800-compact 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x800-cores_0001.png" alt="color-slow-480x800-cores 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x800-default_0001.png" alt="color-slow-480x800-default 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x800-top_0001.png" alt="color-slow-480x800-top 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x320-compact_0001.png" alt="color-slow-480x320-compact 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x320-cores_0001.png" alt="color-slow-480x320-cores 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x320-default_0001.png" alt="color-slow-480x320-default 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x320-top_0001.png" alt="color-slow-480x320-top 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x480-compact_0001.png" alt="color-slow-320x480-compact 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x480-cores_0001.png" alt="color-slow-320x480-cores 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x480-default_0001.png" alt="color-slow-320x480-default 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x480-top_0001.png" alt="color-slow-320x480-top 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-400x300-compact_0001.png" alt="color-slow-400x300-compact 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-400x300-cores_0001.png" alt="color-slow-400x300-cores 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-400x300-default_0001.png" alt="color-slow-400x300-default 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-400x300-top_0001.png" alt="color-slow-400x300-top 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-300x400-compact_0001.png" alt="color-slow-300x400-compact 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-300x400-cores_0001.png" alt="color-slow-300x400-cores 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-300x400-default_0001.png" alt="color-slow-300x400-default 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-300x400-top_0001.png" alt="color-slow-300x400-top 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x240-compact_0001.png" alt="color-slow-320x240-compact 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x240-cores_0001.png" alt="color-slow-320x240-cores 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x240-default_0001.png" alt="color-slow-320x240-default 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x240-top_0001.png" alt="color-slow-320x240-top 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x320-compact_0001.png" alt="color-slow-240x320-compact 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x320-cores_0001.png" alt="color-slow-240x320-cores 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x320-default_0001.png" alt="color-slow-240x320-default 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x320-top_0001.png" alt="color-slow-240x320-top 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x240-compact_0001.png" alt="color-slow-240x240-compact 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x240-cores_0001.png" alt="color-slow-240x240-cores 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x240-default_0001.png" alt="color-slow-240x240-default 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x240-top_0001.png" alt="color-slow-240x240-top 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-264x176-compact_0001.png" alt="color-slow-264x176-compact 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-264x176-cores_0001.png" alt="color-slow-264x176-cores 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-264x176-default_0001.png" alt="color-slow-264x176-default 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-264x176-top_0001.png" alt="color-slow-264x176-top 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-176x264-compact_0001.png" alt="color-slow-176x264-compact 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-176x264-cores_0001.png" alt="color-slow-176x264-cores 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-176x264-default_0001.png" alt="color-slow-176x264-default 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-176x264-top_0001.png" alt="color-slow-176x264-top 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-200x200-compact_0001.png" alt="color-slow-200x200-compact 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-200x200-cores_0001.png" alt="color-slow-200x200-cores 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-200x200-default_0001.png" alt="color-slow-200x200-default 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-200x200-top_0001.png" alt="color-slow-200x200-top 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-296x128-compact_0001.png" alt="color-slow-296x128-compact 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-296x128-cores_0001.png" alt="color-slow-296x128-cores 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-296x128-default_0001.png" alt="color-slow-296x128-default 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-296x128-top_0001.png" alt="color-slow-296x128-top 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x296-compact_0001.png" alt="color-slow-128x296-compact 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x296-cores_0001.png" alt="color-slow-128x296-cores 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x296-default_0001.png" alt="color-slow-128x296-default 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x296-top_0001.png" alt="color-slow-128x296-top 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x135-compact_0001.png" alt="color-slow-240x135-compact 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x135-cores_0001.png" alt="color-slow-240x135-cores 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x135-default_0001.png" alt="color-slow-240x135-default 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x135-top_0001.png" alt="color-slow-240x135-top 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-135x240-compact_0001.png" alt="color-slow-135x240-compact 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-135x240-cores_0001.png" alt="color-slow-135x240-cores 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-135x240-default_0001.png" alt="color-slow-135x240-default 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-135x240-top_0001.png" alt="color-slow-135x240-top 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-250x122-compact_0001.png" alt="color-slow-250x122-compact 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-250x122-cores_0001.png" alt="color-slow-250x122-cores 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-250x122-default_0001.png" alt="color-slow-250x122-default 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-250x122-top_0001.png" alt="color-slow-250x122-top 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-122x250-compact_0001.png" alt="color-slow-122x250-compact 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-122x250-cores_0001.png" alt="color-slow-122x250-cores 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-122x250-default_0001.png" alt="color-slow-122x250-default 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-122x250-top_0001.png" alt="color-slow-122x250-top 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-212x104-compact_0001.png" alt="color-slow-212x104-compact 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-212x104-cores_0001.png" alt="color-slow-212x104-cores 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-212x104-default_0001.png" alt="color-slow-212x104-default 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-212x104-top_0001.png" alt="color-slow-212x104-top 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-104x212-compact_0001.png" alt="color-slow-104x212-compact 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-104x212-cores_0001.png" alt="color-slow-104x212-cores 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-104x212-default_0001.png" alt="color-slow-104x212-default 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-104x212-top_0001.png" alt="color-slow-104x212-top 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x128-compact_0001.png" alt="color-slow-160x128-compact 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x128-cores_0001.png" alt="color-slow-160x128-cores 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x128-default_0001.png" alt="color-slow-160x128-default 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x128-top_0001.png" alt="color-slow-160x128-top 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x160-compact_0001.png" alt="color-slow-128x160-compact 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x160-cores_0001.png" alt="color-slow-128x160-cores 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x160-default_0001.png" alt="color-slow-128x160-default 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x160-top_0001.png" alt="color-slow-128x160-top 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x128-compact_0001.png" alt="color-slow-128x128-compact 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x128-cores_0001.png" alt="color-slow-128x128-cores 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x128-default_0001.png" alt="color-slow-128x128-default 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x128-top_0001.png" alt="color-slow-128x128-top 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x80-compact_0001.png" alt="color-slow-160x80-compact 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x80-cores_0001.png" alt="color-slow-160x80-cores 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x80-default_0001.png" alt="color-slow-160x80-default 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x80-top_0001.png" alt="color-slow-160x80-top 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-80x160-compact_0001.png" alt="color-slow-80x160-compact 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-80x160-cores_0001.png" alt="color-slow-80x160-cores 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-80x160-default_0001.png" alt="color-slow-80x160-default 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-80x160-top_0001.png" alt="color-slow-80x160-top 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x64-compact_0001.png" alt="color-slow-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x64-cores_0001.png" alt="color-slow-128x64-cores 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x64-default_0001.png" alt="color-slow-128x64-default 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x64-top_0001.png" alt="color-slow-128x64-top 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-64x128-compact_0001.png" alt="color-slow-64x128-compact 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-64x128-cores_0001.png" alt="color-slow-64x128-cores 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-64x128-default_0001.png" alt="color-slow-64x128-default 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-64x128-top_0001.png" alt="color-slow-64x128-top 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x32-compact_0001.png" alt="color-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-32x128-compact_0001.png" alt="color-slow-32x128-compact 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/grayscale-fast-800x480-compact_0001.png" alt="grayscale-fast-800x480-compact 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-800x480-cores_0001.png" alt="grayscale-fast-800x480-cores 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-800x480-default_0001.png" alt="grayscale-fast-800x480-default 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-800x480-top_0001.png" alt="grayscale-fast-800x480-top 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x800-compact_0001.png" alt="grayscale-fast-480x800-compact 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x800-cores_0001.png" alt="grayscale-fast-480x800-cores 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x800-default_0001.png" alt="grayscale-fast-480x800-default 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x800-top_0001.png" alt="grayscale-fast-480x800-top 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x320-compact_0001.png" alt="grayscale-fast-480x320-compact 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x320-cores_0001.png" alt="grayscale-fast-480x320-cores 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x320-default_0001.png" alt="grayscale-fast-480x320-default 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x320-top_0001.png" alt="grayscale-fast-480x320-top 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x480-compact_0001.png" alt="grayscale-fast-320x480-compact 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x480-cores_0001.png" alt="grayscale-fast-320x480-cores 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x480-default_0001.png" alt="grayscale-fast-320x480-default 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x480-top_0001.png" alt="grayscale-fast-320x480-top 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x240-compact_0001.png" alt="grayscale-fast-320x240-compact 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x240-cores_0001.png" alt="grayscale-fast-320x240-cores 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x240-default_0001.png" alt="grayscale-fast-320x240-default 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x240-top_0001.png" alt="grayscale-fast-320x240-top 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x320-compact_0001.png" alt="grayscale-fast-240x320-compact 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x320-cores_0001.png" alt="grayscale-fast-240x320-cores 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x320-default_0001.png" alt="grayscale-fast-240x320-default 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x320-top_0001.png" alt="grayscale-fast-240x320-top 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x240-compact_0001.png" alt="grayscale-fast-240x240-compact 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x240-cores_0001.png" alt="grayscale-fast-240x240-cores 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x240-default_0001.png" alt="grayscale-fast-240x240-default 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x240-top_0001.png" alt="grayscale-fast-240x240-top 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x135-compact_0001.png" alt="grayscale-fast-240x135-compact 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x135-cores_0001.png" alt="grayscale-fast-240x135-cores 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x135-default_0001.png" alt="grayscale-fast-240x135-default 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x135-top_0001.png" alt="grayscale-fast-240x135-top 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-135x240-compact_0001.png" alt="grayscale-fast-135x240-compact 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-135x240-cores_0001.png" alt="grayscale-fast-135x240-cores 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-135x240-default_0001.png" alt="grayscale-fast-135x240-default 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-135x240-top_0001.png" alt="grayscale-fast-135x240-top 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x128-compact_0001.png" alt="grayscale-fast-160x128-compact 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x128-cores_0001.png" alt="grayscale-fast-160x128-cores 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x128-default_0001.png" alt="grayscale-fast-160x128-default 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x128-top_0001.png" alt="grayscale-fast-160x128-top 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x160-compact_0001.png" alt="grayscale-fast-128x160-compact 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x160-cores_0001.png" alt="grayscale-fast-128x160-cores 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x160-default_0001.png" alt="grayscale-fast-128x160-default 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x160-top_0001.png" alt="grayscale-fast-128x160-top 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x128-compact_0001.png" alt="grayscale-fast-128x128-compact 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x128-cores_0001.png" alt="grayscale-fast-128x128-cores 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x128-default_0001.png" alt="grayscale-fast-128x128-default 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x128-top_0001.png" alt="grayscale-fast-128x128-top 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x80-compact_0001.png" alt="grayscale-fast-160x80-compact 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x80-cores_0001.png" alt="grayscale-fast-160x80-cores 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x80-default_0001.png" alt="grayscale-fast-160x80-default 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x80-top_0001.png" alt="grayscale-fast-160x80-top 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-80x160-compact_0001.png" alt="grayscale-fast-80x160-compact 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-80x160-cores_0001.png" alt="grayscale-fast-80x160-cores 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-80x160-default_0001.png" alt="grayscale-fast-80x160-default 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-80x160-top_0001.png" alt="grayscale-fast-80x160-top 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/grayscale-slow-800x480-compact_0001.png" alt="grayscale-slow-800x480-compact 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-800x480-cores_0001.png" alt="grayscale-slow-800x480-cores 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-800x480-default_0001.png" alt="grayscale-slow-800x480-default 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-800x480-top_0001.png" alt="grayscale-slow-800x480-top 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x800-compact_0001.png" alt="grayscale-slow-480x800-compact 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x800-cores_0001.png" alt="grayscale-slow-480x800-cores 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x800-default_0001.png" alt="grayscale-slow-480x800-default 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x800-top_0001.png" alt="grayscale-slow-480x800-top 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x320-compact_0001.png" alt="grayscale-slow-480x320-compact 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x320-cores_0001.png" alt="grayscale-slow-480x320-cores 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x320-default_0001.png" alt="grayscale-slow-480x320-default 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x320-top_0001.png" alt="grayscale-slow-480x320-top 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x480-compact_0001.png" alt="grayscale-slow-320x480-compact 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x480-cores_0001.png" alt="grayscale-slow-320x480-cores 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x480-default_0001.png" alt="grayscale-slow-320x480-default 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x480-top_0001.png" alt="grayscale-slow-320x480-top 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-400x300-compact_0001.png" alt="grayscale-slow-400x300-compact 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-400x300-cores_0001.png" alt="grayscale-slow-400x300-cores 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-400x300-default_0001.png" alt="grayscale-slow-400x300-default 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-400x300-top_0001.png" alt="grayscale-slow-400x300-top 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-300x400-compact_0001.png" alt="grayscale-slow-300x400-compact 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-300x400-cores_0001.png" alt="grayscale-slow-300x400-cores 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-300x400-default_0001.png" alt="grayscale-slow-300x400-default 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-300x400-top_0001.png" alt="grayscale-slow-300x400-top 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x240-compact_0001.png" alt="grayscale-slow-320x240-compact 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x240-cores_0001.png" alt="grayscale-slow-320x240-cores 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x240-default_0001.png" alt="grayscale-slow-320x240-default 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x240-top_0001.png" alt="grayscale-slow-320x240-top 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x320-compact_0001.png" alt="grayscale-slow-240x320-compact 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x320-cores_0001.png" alt="grayscale-slow-240x320-cores 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x320-default_0001.png" alt="grayscale-slow-240x320-default 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x320-top_0001.png" alt="grayscale-slow-240x320-top 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x240-compact_0001.png" alt="grayscale-slow-240x240-compact 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x240-cores_0001.png" alt="grayscale-slow-240x240-cores 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x240-default_0001.png" alt="grayscale-slow-240x240-default 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x240-top_0001.png" alt="grayscale-slow-240x240-top 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-264x176-compact_0001.png" alt="grayscale-slow-264x176-compact 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-264x176-cores_0001.png" alt="grayscale-slow-264x176-cores 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-264x176-default_0001.png" alt="grayscale-slow-264x176-default 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-264x176-top_0001.png" alt="grayscale-slow-264x176-top 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-176x264-compact_0001.png" alt="grayscale-slow-176x264-compact 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-176x264-cores_0001.png" alt="grayscale-slow-176x264-cores 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-176x264-default_0001.png" alt="grayscale-slow-176x264-default 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-176x264-top_0001.png" alt="grayscale-slow-176x264-top 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-200x200-compact_0001.png" alt="grayscale-slow-200x200-compact 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-200x200-cores_0001.png" alt="grayscale-slow-200x200-cores 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-200x200-default_0001.png" alt="grayscale-slow-200x200-default 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-200x200-top_0001.png" alt="grayscale-slow-200x200-top 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x296-compact_0001.png" alt="grayscale-slow-128x296-compact 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x296-cores_0001.png" alt="grayscale-slow-128x296-cores 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x296-default_0001.png" alt="grayscale-slow-128x296-default 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x296-top_0001.png" alt="grayscale-slow-128x296-top 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x135-compact_0001.png" alt="grayscale-slow-240x135-compact 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x135-cores_0001.png" alt="grayscale-slow-240x135-cores 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x135-default_0001.png" alt="grayscale-slow-240x135-default 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x135-top_0001.png" alt="grayscale-slow-240x135-top 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-135x240-compact_0001.png" alt="grayscale-slow-135x240-compact 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-135x240-cores_0001.png" alt="grayscale-slow-135x240-cores 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-135x240-default_0001.png" alt="grayscale-slow-135x240-default 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-135x240-top_0001.png" alt="grayscale-slow-135x240-top 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-250x122-compact_0001.png" alt="grayscale-slow-250x122-compact 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-250x122-cores_0001.png" alt="grayscale-slow-250x122-cores 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-250x122-default_0001.png" alt="grayscale-slow-250x122-default 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-250x122-top_0001.png" alt="grayscale-slow-250x122-top 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-122x250-compact_0001.png" alt="grayscale-slow-122x250-compact 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-122x250-cores_0001.png" alt="grayscale-slow-122x250-cores 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-122x250-default_0001.png" alt="grayscale-slow-122x250-default 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-122x250-top_0001.png" alt="grayscale-slow-122x250-top 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-212x104-compact_0001.png" alt="grayscale-slow-212x104-compact 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-212x104-cores_0001.png" alt="grayscale-slow-212x104-cores 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-212x104-default_0001.png" alt="grayscale-slow-212x104-default 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-212x104-top_0001.png" alt="grayscale-slow-212x104-top 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-104x212-compact_0001.png" alt="grayscale-slow-104x212-compact 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-104x212-cores_0001.png" alt="grayscale-slow-104x212-cores 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-104x212-default_0001.png" alt="grayscale-slow-104x212-default 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-104x212-top_0001.png" alt="grayscale-slow-104x212-top 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x128-compact_0001.png" alt="grayscale-slow-160x128-compact 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x128-cores_0001.png" alt="grayscale-slow-160x128-cores 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x128-default_0001.png" alt="grayscale-slow-160x128-default 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x128-top_0001.png" alt="grayscale-slow-160x128-top 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x160-compact_0001.png" alt="grayscale-slow-128x160-compact 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x160-cores_0001.png" alt="grayscale-slow-128x160-cores 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x160-default_0001.png" alt="grayscale-slow-128x160-default 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x160-top_0001.png" alt="grayscale-slow-128x160-top 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x128-compact_0001.png" alt="grayscale-slow-128x128-compact 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x128-cores_0001.png" alt="grayscale-slow-128x128-cores 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x128-default_0001.png" alt="grayscale-slow-128x128-default 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x128-top_0001.png" alt="grayscale-slow-128x128-top 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x80-compact_0001.png" alt="grayscale-slow-160x80-compact 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x80-cores_0001.png" alt="grayscale-slow-160x80-cores 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x80-default_0001.png" alt="grayscale-slow-160x80-default 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x80-top_0001.png" alt="grayscale-slow-160x80-top 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-80x160-compact_0001.png" alt="grayscale-slow-80x160-compact 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-80x160-cores_0001.png" alt="grayscale-slow-80x160-cores 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-80x160-default_0001.png" alt="grayscale-slow-80x160-default 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-80x160-top_0001.png" alt="grayscale-slow-80x160-top 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x64-compact_0001.png" alt="grayscale-slow-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x64-cores_0001.png" alt="grayscale-slow-128x64-cores 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x64-default_0001.png" alt="grayscale-slow-128x64-default 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x64-top_0001.png" alt="grayscale-slow-128x64-top 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-64x128-compact_0001.png" alt="grayscale-slow-64x128-compact 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-64x128-cores_0001.png" alt="grayscale-slow-64x128-cores 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-64x128-default_0001.png" alt="grayscale-slow-64x128-default 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-64x128-top_0001.png" alt="grayscale-slow-64x128-top 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x32-compact_0001.png" alt="grayscale-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-32x128-compact_0001.png" alt="grayscale-slow-32x128-compact 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/mono-fast-128x64-compact_0001.png" alt="mono-fast-128x64-compact 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x64-cores_0001.png" alt="mono-fast-128x64-cores 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x64-default_0001.png" alt="mono-fast-128x64-default 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x64-top_0001.png" alt="mono-fast-128x64-top 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-64x128-compact_0001.png" alt="mono-fast-64x128-compact 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-64x128-cores_0001.png" alt="mono-fast-64x128-cores 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-64x128-default_0001.png" alt="mono-fast-64x128-default 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-64x128-top_0001.png" alt="mono-fast-64x128-top 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x32-compact_0001.png" alt="mono-fast-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-32x128-compact_0001.png" alt="mono-fast-32x128-compact 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/system/mono-slow-800x480-compact_0001.png" alt="mono-slow-800x480-compact 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-800x480-cores_0001.png" alt="mono-slow-800x480-cores 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-800x480-default_0001.png" alt="mono-slow-800x480-default 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-800x480-top_0001.png" alt="mono-slow-800x480-top 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-480x320-compact_0001.png" alt="mono-slow-480x320-compact 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-480x320-cores_0001.png" alt="mono-slow-480x320-cores 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-480x320-default_0001.png" alt="mono-slow-480x320-default 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-480x320-top_0001.png" alt="mono-slow-480x320-top 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x480-compact_0001.png" alt="mono-slow-320x480-compact 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x480-cores_0001.png" alt="mono-slow-320x480-cores 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x480-default_0001.png" alt="mono-slow-320x480-default 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x480-top_0001.png" alt="mono-slow-320x480-top 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x240-compact_0001.png" alt="mono-slow-320x240-compact 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x240-cores_0001.png" alt="mono-slow-320x240-cores 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x240-default_0001.png" alt="mono-slow-320x240-default 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x240-top_0001.png" alt="mono-slow-320x240-top 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x320-compact_0001.png" alt="mono-slow-240x320-compact 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x320-cores_0001.png" alt="mono-slow-240x320-cores 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x320-default_0001.png" alt="mono-slow-240x320-default 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x320-top_0001.png" alt="mono-slow-240x320-top 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x240-compact_0001.png" alt="mono-slow-240x240-compact 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x240-cores_0001.png" alt="mono-slow-240x240-cores 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x240-default_0001.png" alt="mono-slow-240x240-default 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x240-top_0001.png" alt="mono-slow-240x240-top 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x135-compact_0001.png" alt="mono-slow-240x135-compact 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x135-cores_0001.png" alt="mono-slow-240x135-cores 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x135-default_0001.png" alt="mono-slow-240x135-default 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x135-top_0001.png" alt="mono-slow-240x135-top 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-135x240-compact_0001.png" alt="mono-slow-135x240-compact 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-135x240-cores_0001.png" alt="mono-slow-135x240-cores 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-135x240-default_0001.png" alt="mono-slow-135x240-default 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-135x240-top_0001.png" alt="mono-slow-135x240-top 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x128-compact_0001.png" alt="mono-slow-160x128-compact 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x128-cores_0001.png" alt="mono-slow-160x128-cores 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x128-default_0001.png" alt="mono-slow-160x128-default 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x128-top_0001.png" alt="mono-slow-160x128-top 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x160-compact_0001.png" alt="mono-slow-128x160-compact 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x160-cores_0001.png" alt="mono-slow-128x160-cores 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x160-default_0001.png" alt="mono-slow-128x160-default 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x160-top_0001.png" alt="mono-slow-128x160-top 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x128-compact_0001.png" alt="mono-slow-128x128-compact 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x128-cores_0001.png" alt="mono-slow-128x128-cores 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x128-default_0001.png" alt="mono-slow-128x128-default 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x128-top_0001.png" alt="mono-slow-128x128-top 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x80-compact_0001.png" alt="mono-slow-160x80-compact 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x80-cores_0001.png" alt="mono-slow-160x80-cores 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x80-default_0001.png" alt="mono-slow-160x80-default 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x80-top_0001.png" alt="mono-slow-160x80-top 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-80x160-compact_0001.png" alt="mono-slow-80x160-compact 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-80x160-cores_0001.png" alt="mono-slow-80x160-cores 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-80x160-default_0001.png" alt="mono-slow-80x160-default 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-80x160-top_0001.png" alt="mono-slow-80x160-top 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-64x128-compact_0001.png" alt="mono-slow-64x128-compact 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-64x128-cores_0001.png" alt="mono-slow-64x128-cores 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-64x128-default_0001.png" alt="mono-slow-64x128-default 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-64x128-top_0001.png" alt="mono-slow-64x128-top 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x32-compact_0001.png" alt="mono-slow-128x32-compact 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-32x128-compact_0001.png" alt="mono-slow-32x128-compact 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/system/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->

