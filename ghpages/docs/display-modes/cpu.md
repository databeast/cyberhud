# CPU

Live per-core CPU load as a wall of bars, one per core, filling the panel. Each bar's length and color carry the core's load, so a glance across the wall shows how hard the machine is working.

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
