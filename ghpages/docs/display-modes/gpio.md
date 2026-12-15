# GPIO

The GPIO mode shows what the GPIO header is doing right now: which output pins are driven high or low, what the input pins read, and which buses (SPI, I2C, UART, PWM) are up. It is a live, read-only view with one presentation that adapts to the panel, from a map of the physical 40-pin connector on roomy panels to a compact list on small ones.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/gpio/color-fast-240x240.gif" alt="color-fast-240x240 animation" width="240" height="240" style="width:min(100%,480px)">
  <figcaption>color-fast-240x240</figcaption>
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 gpio
```

## How It Works

The GPIO mode reads the state of each configured GPIO pin from the hardware GPIO manager and reduces it to the functions the header is performing. A standalone output or input pin is one function, shown with its level. All the pins of a recognized bus (SPI0, I2C1, UART0, PWM and so on) collapse into one function for that bus, shown as up. Unconfigured pins are left out. The display redraws on the standard 1-second render-loop tick and only flushes to the panel when the pin-state fingerprint changes, so a stable header causes no redraws.

Data is sourced from the kernel GPIO subsystem via the hardware GPIO manager, so only pins declared in your configuration file appear. When nothing on the header is configured as an output, input or bus, the mode shows a single "GPIO idle" line.

!!! note
    The pins shown depend on your GPIO pin configuration. Only pins declared in your config file appear in this view. See [Pin Assignments](../reference/pin-assignments.md) for details on configuring pins.

## Styles

Every panel gets the same view, laid out to fit; there is no sub-style to choose:

- **Board map** — on panels with room for 20 columns and 2 rows of pads at least 18 pixels apart, the mode draws the physical 40-pin connector at true board positions with no text. Bus pins are filled and glow in their bus's color (cyan for SPI, amber for I2C, emerald for UART, white for other buses). Outputs are filled in the accent color, bright and glowing when high and dimmed when low. Inputs are hollow. Unconfigured pins are faint dots, and power and ground pins are muted squares and diamonds that mark the board's orientation.
- **Live-functions list** — everywhere else, one row per function, outputs first, then inputs, then buses. Each row has an indicator dot and a label such as `17 OUT HI`, `23 IN LO` or `SPI0 up`. Live functions (a high pin or an up bus) use the accent color; the rest are dimmed. Rows spread over the full panel height, rows that do not fit are dropped from the bottom, and a label too wide for the panel is clipped at the edge. On slow panels the dots are dropped and the text uses the full width.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `color` | bool | Color-code live and idle functions on color panels; off draws every label in the accent color | true | true, false |
| `fgcolor` | string | Accent color for live functions on color-capable panels | cyan | cyan, green, amber, red, white, none |

Configure options via the CLI:

```sh
cyberhudctl display gpio <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Activate the GPIO mode on the main region:

```sh
cyberhudctl display set 0 gpio
```

Use an amber accent:

```sh
cyberhudctl display gpio fgcolor=amber
```

Disable color coding (useful for monochrome panels):

```sh
cyberhudctl display gpio color=false
```

Query all current settings:

```sh
cyberhudctl display gpio
```

This returns all key=value pairs reflecting the active configuration.

## Panel Compatibility

The GPIO mode is non-interactive (read-only) and works on all panels regardless of input controls or resolution. It does not require buttons or joystick input — it only observes configured GPIO states. On monochrome panels, pin state indicators use on/off pixel patterns instead of color-coded values. On slow-refresh panels, the display updates only when a pin state changes rather than on a continuous timer.

| Capability | Description | Behavior |
|---|---|---|
| MonoFast | Fast-refresh monochrome OLED (128×32, 128×64, 128×128) | Fully supported — pin states shown as text labels with on/off indicators in white |
| MonoSlow | Slow-refresh monochrome (122×250, 176×264, 200×200, 296×128, 400×300, 480×800, 800×480) | Fully supported — static pin state view, refreshes only on state change |
| GrayscaleFast | Fast-refresh grayscale (160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — grayscale intensity indicators for pin states |
| GrayscaleSlow | Slow-refresh grayscale (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static grayscale pin state view, refreshes on state change |
| ColorFast | Fast-refresh color TFT (128×128, 160×80, 240×135, 240×240, 320×240, 480×320, 800×480) | Fully supported — live functions in the accent color, idle ones dimmed, with real-time updates |
| ColorSlow | Slow-refresh color (122×250, 176×264, 200×200, 400×300, 800×480) | Fully supported — static color pin state view, refreshes on state change |

For interactive pin control (toggling output pins), see [GPIO Control](gpio_control.md).

!!! tip
    Give the mode a large panel (at least 360×36 pixels of content area) to get the board map: the position of a glowing pad tells you which pin it is, so you can see at a glance which bus is up and which outputs are driven.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [GPIO Control](gpio_control.md) — interactive mode for toggling output pins
- [Pin Assignments](../reference/pin-assignments.md) — configure which pins appear in this view
- [Dashboard](dashboard.md) — consolidated status view including GPIO state summary


