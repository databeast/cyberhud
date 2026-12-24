# GPIO

The GPIO mode shows what the GPIO header is doing right now: which output pins are driven high or low, what the input pins read, and which buses (SPI, I2C, UART, PWM) are up. It is a live, read-only view that adapts to the panel, from a map of the physical 40-pin connector on roomy panels to a paged list on small ones, and a `map` sub-style draws the connector on any panel.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/gpio/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->



## Quick Start

```sh
cyberhudctl display set 0 gpio
```

## How It Works

The hardware GPIO manager reads every pin's function and level from the SoC 50 times a second, whichever program configured the pin, and the mode reduces what it reads to the functions the header is performing. A standalone output or input pin is one function, shown with its level. A pin that keeps changing level (two or more changes within 2 seconds, such as a blinking LED) is shown as cycling, with its rate, such as `17 OUT ~1Hz`, rather than as whichever level the frame happened to catch; it is steady again after 2 seconds without a change. An input pin counts as in use once cyberhud has configured it or its level has changed: every pin is an input at power-up, so an input that has never moved is left out with the idle pins. On a Raspberry Pi 5, where an unused pin has no function at all, an input also counts as in use as soon as a program selects it as a GPIO.

The registers are read directly, without touching any pin's configuration: through periph on a Raspberry Pi 1 to 4, and by mapping `/dev/gpiomem0` read-only on a Raspberry Pi 5, as Raspberry Pi's `pinctrl` tool does. The daemon needs read access to that device (root, or membership of the `gpio` group); without it, the log says so and the view shows only the pins cyberhud itself configured. All the pins of a recognized bus (SPI0, I2C1, UART0, PWM and so on) collapse into one function for that bus, shown as up. Unconfigured pins are left out. The display is rebuilt on the standard 1-second render-loop tick, and a frame identical to the one on the panel is not sent to the hardware again, so a stable header causes no panel updates.

Data is sourced from the kernel GPIO subsystem via the hardware GPIO manager, which watches every header GPIO from 2 to 27 except the pins the display panel itself uses. When nothing on the header is configured as an output, input or bus, the mode shows a single "GPIO idle" line.

!!! note
    The pins the panel uses (its bus, its control pins, its buttons, and any pins its kernel driver takes) are left out of this view, since they are not yours to use. The panel's pin report lists them. See [Pin Assignments](../reference/pin-assignments.md).

## Styles

By default every panel gets the live-functions view, laid out to fit:

- **Board map** — on panels with room for 20 pin pairs along the long side and 2 across the short side, with pads at least 18 pixels apart, the mode draws the physical 40-pin connector at true board positions with no text. A tall panel stands the connector on its side. Bus pins are filled and glow in their bus's color (cyan for SPI, amber for I2C, emerald for UART, white for other buses). Outputs are filled in the accent color, bright and glowing when high and dimmed when low. Inputs are hollow. A cycling pin is a filled rounded square. Unconfigured pins, and the pins the panel uses, are faint dots, and power and ground pins are muted squares and diamonds that mark the board's orientation.
- **Live-functions list** — everywhere else, one row per function, outputs first, then inputs, then buses. Each row has an indicator dot and a label such as `17 OUT HI`, `23 IN LO`, `4 OUT ~2Hz` or `SPI0 up`; a cycling pin's dot is a rounded square. Live functions (a high pin or an up bus) use the accent color; the rest are dimmed. Rows spread over the full panel height, and a label too wide for the panel is clipped at the edge. On slow panels the dots are dropped and the text uses the full width.

When the list has more rows than the panel holds, it is split into pages. Each page stays up for `dwell` seconds (2 by default) and the pages turn in order; a column of dots on the right edge shows how many pages there are and which one is up. When a function on a page that is not showing changes state, its page comes up at once, so a change is never missed while it waits for its turn. A cycling pin's level changes do not count, so a blinking LED does not hold the list on its page; a pin starting or stopping cycling does.

The `buses` sub-style lists each bus on the header in detail, on every panel. Each bus gets a header row with its name, how busy it was and, for I2C, its clock (`I2C1 100kHz 3% busy, shared`), a row of its pins by role and header position (`MOSI 19 MISO 21 SCLK 23 CE0 24 CE1 26`), and a row for each thing on it:

- **SPI** — each chip select, with the kernel device behind it (`spidev` for a device user programs open, a kernel driver's name, or `no device`) and how busy it was.
- **I2C** — each device the kernel knows, named by its driver, and each device the STEMMA scanner has found while the [STEMMA](stemma.md) mode is on screen somewhere; a device that stopped answering is marked with a leading `-`. The bus view never starts the scanner itself, because its probes would show up as bus use.
- **UART** — how busy the transmit and receive lines were.
- **PWM** — each output's duty cycle.

"Busy" is the share of the last 2 seconds' samples in which the line was away from its idle level: a chip select asserted, an I2C clock or a UART line low. It is a statistical estimate from 50 samples a second, not a count of bytes. A bus the display panel also uses, such as an I2C display's I2C1, is marked `shared`; in the live-functions list it reads `I2C1 up shared`. A bus view too long for the panel pages the same way the list does.

The `panel` sub-style lists the pins the display panel itself uses, which every other view leaves out: the screen's pins under one header (its bus, `DC`, `RST`, `BL`, `BUSY`, and any pins its kernel driver takes), and the panel's buttons under another. Each row is the function, its GPIO number and what the pin is doing right now, read the same passive way as the rest of the header: `DC 25 >10Hz` while the screen is being drawn, `BL 24 HI` with the backlight on, `KEY1 21 LO` while that button is held, `MOSI 10 SPI0` for a bus pin. A function spread over many pins, such as a DPI panel's video bus, is one row counting them. Pins of a bus the panel shares are marked `shared`.

The `map` sub-style draws the board map on every panel, however small, shrinking the pads to fit: on a 128×32 strip each pad is a few pixels, and position alone tells you which pin it is. Small pads are drawn without glow, and inputs as a thin ring, so the shapes still read on a monochrome panel.

## Options

--8<-- "_generated/options/gpio.md"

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

Draw the board map even on a small panel:

```sh
cyberhudctl display gpio substyle=map
```

Show each bus in detail:

```sh
cyberhudctl display gpio substyle=buses
```

Show the pins the display panel itself uses:

```sh
cyberhudctl display gpio substyle=panel
```

Keep each page of a long list up for 5 seconds:

```sh
cyberhudctl display gpio dwell=5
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

The GPIO mode is read-only and works on all panels regardless of input controls or resolution. It only observes configured GPIO states. On panels that cannot show color, text and indicators are drawn bright in the accent. On slow-refresh panels the indicator dots are dropped, because the text row already carries each function's identity and state, and the display changes only when a pin state does.

| Capability | Behavior |
|---|---|
| Roomy panels (at any capability, when 20 pads along and 2 across are legible) | The 40-pin connector drawn as a live board map. |
| Other fast panels | One row per live function with an indicator dot: lit for a live function, dimmed for a LOW pin; paged when the rows do not fit. |
| Other slow panels | The same rows without the indicator dots, paged the same way. |
| Any panel, with `substyle=map` | The board map, scaled down to the panel. |
| Any panel, with `substyle=buses` | Each bus in detail, paged when it does not fit. |
| Any panel, with `substyle=panel` | The display panel's own pins and what each is doing, paged when they do not fit. |

For interactive pin control (toggling output pins), see [GPIO Control](gpio_control.md).

!!! tip
    Give the mode a large panel (at least 360 pixels of content along its long side and 36 across) to get the board map by default: the position of a glowing pad tells you which pin it is, so you can see at a glance which bus is up and which outputs are driven.

## Actions

The GPIO mode advertises these actions, in order. Bind them to your panel's inputs as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Next page | `next_page` | Turn a paged view to the next page now, which then stays up for a full dwell |
| Next style | `next_style` | Switch to the next sub-style |
| Previous page | `prev_page` | Turn a paged view to the previous page |
| Hold page | `hold_page` | Stop the timed page turning, or start it again; a change on another page still brings that page up |
| Previous style | `prev_style` | Switch to the previous sub-style |

A panel's baseline bindings give its buttons these actions in this order, so a panel with two spare buttons can page and switch views.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [GPIO Control](gpio_control.md) — interactive mode for toggling output pins
- [Pin Assignments](../reference/pin-assignments.md) — configure which pins appear in this view
- [Dashboard](dashboard.md) — consolidated status view including GPIO state summary


