# Systemd Boot

Boot progress and target transition diagnostics. Displays systemd target activation states during startup, providing visual confirmation that critical services initialized correctly. This mode is shown briefly on daemon boot before transitioning to the configured default.

## Quick Start

```sh
cyberhudctl display set 0 systemd
```

## How It Works

The systemd mode renders boot progress as text rows showing the desired target, currently loading target, last loaded target, and an active/total target count — with a color-coded accent gradient background on color panels that advances proportionally to boot completion (active targets / total targets). On monochrome panels, the gradient is suppressed and only text rows are rendered.

The display updates on each render-loop tick by polling `systemctl` for target state: querying the default target, listing active jobs, checking whether `multi-user.target` is active, and enumerating all targets with their states. This makes updates effectively continuous during boot — the display reflects each target transition as it happens. Once `multi-user.target` becomes active, the mode marks boot as complete and automatically transitions to the panel's configured default mode.

The data source is the `systemctl` command-line interface queried via subprocess calls. When `systemctl` is unavailable (non-Linux systems or early boot before systemd is accessible), the mode falls back to a heuristic state machine: 0% with no target loading, 50% with first target loading, 75% with multiple targets loaded, and 100% on boot completion. The mode always displays meaningful content — it never shows an empty or error state to the user.

!!! info
    Because this mode transitions away automatically, you will only see it briefly during system boot. It serves as a visual confirmation that critical services initialized correctly.

## Styles

The `style` option controls the visual presentation:

- **default** — multi-line text list showing "Booting...", loaded/loading targets, and desired target. Green "Boot Complete" with check icon when finished. Good general-purpose readout.
- **minimal** — single summary line: "Booting: target" or "Boot Complete". For narrow panels where a multi-line list would overflow.
- **progress** — horizontal progress bar showing boot completion fraction (active targets / total targets), with a text label below. Clean, visual, instantly readable from across the room.
- **pie** — radial/pie sweep indicator showing the same completion fraction. Compact, works well on small square panels. The sweep fills clockwise as boot advances.
- **verbose** — detailed multi-row diagnostic view with status icons per phase. Shows loaded targets history, current loading target, desired final target, and progress count. Uses small fonts to pack maximum information. This is the troubleshooting view.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Resolution-specific visual presentation style for boot progress display layout | | Resolution-specific style names |
| `color_accent` | string | Accent color for boot progress indicators and phase highlighting on color panels | amber | cyan, green, amber, red, white, none |
| `decrypt` | bool | Resolve stage labels out of scrambled glyphs | true | true, false |
| `fade` | bool | Fade rows in, recede reached stages, fade everything out at handoff | true | true, false |
| `sweep` | bool | Scanline pass when a stage is reached and when boot completes | true | true, false |
| `odometer` | bool | Roll the T+ counter and boot time on digit wheels | true | true, false |
| `blink` | bool | Blink the active stage's marker and pip | true | true, false |
| `brackets` | bool | Corner brackets framing the panel | true | true, false |

Every effect is on by default. Slow-refresh (e-paper) panels never animate, whatever these say; they show the settled frame.

The moving floor beneath the ladder is the shared [wallpaper](../configuration/wallpaper.md): systemd defaults to `wallpaper=grid-shimmer` in its accent (just the grid on monochrome panels, none on panels under 48 pixels). Systemd also accepts the shared [border frame](../configuration/border-frame.md) keys.

Configure options via the CLI:

```sh
cyberhudctl display systemd <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Calm the screen down: keep the ladder, drop the moving floor:

```sh
cyberhudctl display systemd wallpaper=none
```

Plain text, no animation at all:

```sh
cyberhudctl display systemd decrypt=false fade=false sweep=false odometer=false blink=false
```

Use a green accent:

```sh
cyberhudctl display systemd color_accent=green
```

Query current settings:

```sh
cyberhudctl display systemd
```

This returns all key=value pairs reflecting the active configuration.

## Progress Calculation

The `progress` and `pie` styles compute boot completion as:

```
fraction = active_targets / total_targets
```

Target counts are read from `systemctl list-units --type=target --all --no-legend`. Each target with an "active" state contributes to the numerator. When target enumeration is unavailable (early boot or non-Linux), the mode falls back to a state-machine heuristic:

- 0% — no target loading yet
- 50% — first target loading
- 75% — at least one target loaded, another loading
- 100% — boot complete

## Border Frame

Systemd accepts the shared `border_*` keys described in [Border Frame](../configuration/border-frame.md). It draws no frame unless you turn one on, for example with `border=true`.

## Layout Behavior

All styles optimize for the available panel space:

- **Adaptive fonts** — the largest available font that fits the panel width is selected automatically.
- **Horizontal centering** — text rows are centered within the effective width (accounting for border inset).
- **Vertical centering** — the content block is centered vertically in the available space.
- **Row truncation** — rows exceeding the panel width are truncated with an ellipsis.

The `verbose` style uses smaller fonts (ascii-4x6 or ascii-3x5) to fit more diagnostic rows, while `progress` and `pie` use larger fonts for the summary label since the visual indicator carries most of the information.

## Panel Compatibility

This is a transient boot-time mode that activates automatically during daemon startup and transitions away once boot is complete. It works on all panels regardless of resolution or input configuration. On monochrome panels, the progress indicator renders as text percentage or simple bar without color. On slow-refresh panels, updates are batched to minimize redraws during boot progression.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED (128×32, 128×64, 128×128) | Fully supported — text-based boot progress with periodic refresh during startup |
| MonoSlow | Slow-refresh monochrome (122×250, 176×264, 200×200, 296×128, 400×300, 480×800, 800×480) | Fully supported — static boot status, updates on milestone transitions only |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — grayscale progress indicator with smooth updates |
| GrayscaleSlow | Slow-refresh grayscale (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static boot status, updates on milestone transitions only |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — color progress bar with status-mapped indicators |
| ColorSlow | Slow-refresh color (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static boot status, updates on milestone transitions only |

Non-interactive — pressing K1 or K2 navigates to dashboard.

!!! tip
    Use `style=pie` on small square panels (128×128 or smaller) where text-heavy styles would be cramped. Use `style=verbose` when debugging boot issues — it shows the full target progression.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Systemd Integration](../configuration/systemd.md) — configuring the daemon as a systemd service
- [Configuration](../configuration/index.md) — persistent configuration options
<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->




