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
| MonoSlow | Slow-refresh monochrome e-ink (122×250, 176×264, 200×200, 296×128, 400×300, 480×800, 800×480) | Fully supported: static info frame |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported |
| GrayscaleSlow | Slow-refresh grayscale e-ink (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported: accented hostname, health-tinted uptime |
| ColorSlow | Slow-refresh color e-ink (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported |

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [CPU](cpu.md): live per-core CPU load
- [Load](load.md): processes straining the system right now
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md): persistent configuration options
- [Dashboard](dashboard.md): consolidated status view that includes system health data
- [Cycle](cycle.md): auto-cycles through modes including system
