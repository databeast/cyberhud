# Power

The Power mode shows whether the Raspberry Pi is getting clean power: whether the supply has dipped below the firmware's minimum, whether the CPU has been throttled for it, which USB ports have faulted, and, when a battery is wired up, its voltage, charge and trend. It is a read-only view with an overview and four sub-styles, each on every panel size.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/power/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->

## Quick Start

```sh
cyberhudctl display set 0 power
```

## How It Works

A background sampler reads the host every 2 seconds, independent of the render rate, and the display shows the latest sample.

- **Throttle flags.** The Raspberry Pi firmware keeps a `get_throttled` bit field: whether the supply is under voltage, the ARM clock is capped, the SoC is throttled, or the soft temperature limit is active, each as happening now and as having happened since boot. The mode reads it from sysfs. A kernel without that attribute still has the `rpi_volt` hwmon chip, whose alarm gives the undervoltage flag alone.
- **Kernel log.** The mode reads `/dev/kmsg` for `Undervoltage detected!`, `Voltage normalised`, USB over-current and the USB enumeration failures that a device the supply cannot power produces. Each event is timestamped, so the mode shows when it happened and how often, back to boot.
- **Battery.** A UPS or battery HAT with a kernel driver appears under `/sys/class/power_supply`. The mode reads its voltage, charge and current from there, and keeps the voltage over the last 10 minutes for the trend graph. A battery whose source reports only a voltage has its charge derived from a built-in single-cell LiPo discharge curve; a source that reports a charge keeps its own.

### Battery gauge

A Raspberry Pi has no analog input, so a battery with no kernel driver is read through a chip on I2C or SPI. Name the chip with `gauge`; the mode reads it every 2 seconds while it is on screen.

| Chip (`gauge`) | Bus | Reads | Notes |
|---|---|---|---|
| `ads1115`, `ads1015` | I2C, default address `0x48` | Cell voltage | Through a voltage divider. Set `gauge_channel` (0 to 3) and `gauge_divider`. |
| `mcp3008` | SPI, default bus `SPI0.0` | Cell voltage | Through a voltage divider, against the 3.3 V reference. Set `gauge_channel` (0 to 7) and `gauge_divider`. |
| `ina219` | I2C, default address `0x40` | Bus voltage and current | Set `gauge_shunt` to the shunt resistor in milliohms (100 by default). |
| `max17048` | I2C, address `0x36` | Cell voltage and charge | Reports its own charge, so the built-in curve is not used. |

`gauge_divider` is the ratio of the cell voltage to the voltage at the ADC input: 2 for two equal resistors, which brings a 4.2 V cell down to 2.1 V. A fully charged cell must stay under the ADC's input limit. `gauge_bus` names the bus as the kernel does (`/dev/i2c-1`, `SPI0.0`) and `gauge_addr` overrides the chip's I2C address; leave both unset for the defaults. A gauge that cannot be opened is logged once and tried again every minute.

The ADS and MCP chips report only a voltage. The mode derives the charge from a built-in discharge curve for a single LiPo cell, which reads a little low while the host is drawing power.

The overview shows one headline: the most serious thing wrong, or `POWER OK`. It ranks, from worst: undervoltage now, a low battery, throttling, undervoltage or throttling since boot, USB over-current and USB faults in the last 10 minutes.

!!! note
    Reading `/dev/kmsg` needs the `CAP_SYSLOG` capability when the kernel restricts the log (`kernel.dmesg_restrict=1`, the Raspberry Pi OS default). The packaged `cyberhudd.service` grants it as an ambient capability. If you run the daemon some other way, grant it there. Without it the events and usb views say `NO KERNEL LOG`, and the overview still shows the throttle flags, including the since-boot ones.

## Styles

The overview is the default. Switch between the views with the `substyle` option or the next and previous style actions.

- **Overview** (default) — the headline over a row each for the supply voltage, the throttle state, the battery and USB.
- **`battery`** — the battery's voltage and charge as the headline, what it is doing (charging, discharging, full, or the voltage trend), its draw when known, and its source. Panels with room draw the last 10 minutes of voltage as a line along the bottom. `NO BATTERY` when none is found.
- **`rails`** — one row for each throttle condition (undervoltage, frequency cap, throttle, temperature limit) saying `NOW`, `seen` since boot, or `ok`, then the other power supplies the kernel knows.
- **`events`** — the kernel's power events, newest first, each with its age: `4m UNDERVOLT`, `3m NORMAL`, `12s OVERCURRENT usb1-port2`.
- **`usb`** — each USB port or device that has faulted, with how many times and how long ago, newest first.

### Decoration

Every view is dressed to fit the room the panel has, and each piece is dropped before any text is cut.

- **Status glyph.** A large icon over the headline, or beside it on a wide, short panel, that says what the view is about: a bolt for the supply, a warning, a speedometer for throttling, a battery drawn at its charge level (with a lightning bolt while charging), a crossed USB plug for a fault. A critical state blinks it.
- **Pip strip.** Under the text, the four throttle conditions as pips: hollow for one that has not happened, solid with a cross for one that happened since boot, and blinking for one happening now. The battery view shows the charge as ten segments instead, with the segment being filled blinking while it charges.
- **Row icons.** An icon before each row on panels whose text is tall enough for one.
- **Corner brackets.** Tinted by severity. On a fast panel they extend out of the corners on entrance and breathe, faster in a critical state.
- **Sweeps.** On a fast panel the headline resolves out of scrambled glyphs and a scanline crosses it when it changes, and a scanline passes down the whole panel when a new power event arrives.
- **Wallpaper.** The mode's default is the drifting grid with a shimmer, in the severity color. It is the universal [wallpaper](../configuration/wallpaper.md) decoration, so `wallpaper`, `wallpaper_color` and the other `wallpaper_*` keys change it or turn it off.

Panels with a shorter side under 48 pixels get no brackets or wallpaper, and slow panels draw the settled frame with no blinking or sweeps.

Text is sized to fit and never clipped. On a narrow panel a row falls back to a short form (`UV now`, `72%`), a row that fits neither way is dropped from the end, and a panel too small for the headline shows a bar in the status color.

## Options

--8<-- "_generated/options/power.md"

Configure options via the CLI:

```sh
cyberhudctl display power <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Activate the Power mode on the main region:

```sh
cyberhudctl display set 0 power
```

Show the battery with its trend graph:

```sh
cyberhudctl display power substyle=battery
```

Show the timeline of undervoltage and USB events:

```sh
cyberhudctl display power substyle=events
```

Report the battery low at 30 percent:

```sh
cyberhudctl display power low_battery=30
```

Read a LiPo cell through an ADS1115 on channel 0, behind a divider of two equal resistors:

```sh
cyberhudctl display power gauge=ads1115 gauge_channel=0 gauge_divider=2
```

Query all current settings:

```sh
cyberhudctl display power
```

## Panel Compatibility

The Power mode is read-only and works on all panels. Healthy state is drawn in the accent color, warnings in amber and critical states in red, on panels that show color. Every other panel draws white, because a mid-gray vanishes on a 1-bit panel; the words (`NOW`, `seen`, `UV!`) carry the state. The mode does not animate, so slow panels draw the same frame as fast ones, and a frame identical to the one on the panel is not sent to the hardware again.

| Capability | Behavior |
|---|---|
| Color panels | Status colored by severity; the battery graph in the headline's color. |
| Grayscale and mono panels | White text; state carried by the words. |
| Narrow panels (32 to 64 pixels wide) | Short forms of each row; the graph is dropped. |
| Panels under 72 pixels tall | No battery graph. |

## Actions

The Power mode advertises these actions, in order. Bind them to your panel's inputs as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Next style | `next_style` | Switch to the next sub-style |
| Previous style | `prev_style` | Switch to the previous sub-style |

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Thermal](thermal.md) — temperatures, which also throttle the CPU
- [USB](usb.md) — the devices attached to the host
<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
