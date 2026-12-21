# Gauges

The gauges display mode draws values your own scripts push to it: a printer's nozzle temperature, a battery's charge, a tank level, a build's progress. CyberHUD reads none of them itself. You decide what each gauge measures, how it is drawn, and how the gauges are arranged.

## Quick Start

```sh
cyberhudctl display set 0 gauges
cyberhudctl display gauges set 42
```

## How It Works

You push gauges with `gauges set` or `gauges update`. Each gauge has a label, a value, and a range. The mode draws it in a tile of a grid that fills the panel, and redraws on the next render tick after a push.

Each gauge is drawn as one of nine **types**:

| Type | What it draws |
|------|---------------|
| `linear` | A horizontal bar filling left to right, with the label and number on one row above it |
| `vlinear` | A vertical bar filling bottom to top |
| `segmented` | A horizontal bar in chunks, like an LED ladder |
| `ring` | A ring filling clockwise, with the number inside it when it is big enough |
| `arc` | An open dial sweep, like a speedometer, with the number inside it when it is big enough |
| `pie` | A solid wedge filling clockwise |
| `readout` | The number alone, as large as the tile allows |
| `led` | An indicator lamp: lit, warning, or off |
| `sparkline` | A small graph of the gauge's recent values |

A gauge names its own type with `"type"`. A gauge that names none uses the `type` option, so `gauges type=ring` turns every gauge that did not choose for itself into a ring.

The grid is chosen from the panel's shape and the gauges' types, so four bars stack in one column and four rings make two by two. `columns` and `rows` fix either side, or both. When both are fixed the grid can be smaller than the number of gauges, and the gauges that do not fit are not drawn.

When a tile is too small for everything, the mode drops the label first, then the number, and always keeps the gauge itself.

### Thresholds

A gauge can say when its value deserves attention:

- `warn` and `crit`: the gauge is in warning or critical state when its value is **at or above** them.
- `warn_low` and `crit_low`: the same, when its value is **at or below** them.

A gauge for a battery uses `warn_low` and `crit_low`. A gauge for a temperature uses `warn` and `crit`. A gauge can use both.

Each threshold is drawn as a tick on the gauge. On a color panel the fill and the number turn amber in warning state and red in critical state. A panel that cannot show color draws everything in white and writes the number with a leading `!` for warning or `!!` for critical, so the state still reads.

### Stale values

A script that stops pushing leaves its last value on the panel. Set `stale_after_s` to the longest a gauge may go without a push. A gauge past that shows `--` in place of its number, carries the status `STALE`, and on a color panel is dimmed. The default of `0` never marks a gauge stale.

### Gauges are not saved

The gauges are held in memory only. After a restart the mode shows `NO GAUGES` until your script pushes again, because a value from before the restart would be shown as current when it is not. The options are saved like every other mode's.

## Pushing Gauges

| Command | Effect |
|---------|--------|
| `gauges set <payload>` | Replaces every gauge. An empty payload clears them. |
| `gauges update <payload>` | Replaces the gauges whose labels the payload names and adds the rest. Other gauges are left as they are. |
| `gauges get` | Prints the gauges as a payload. |

`update` replaces a gauge as a whole: a field the new payload leaves out goes back to its default.

A payload is any of:

- a bare number: `42`
- one gauge object: `{"label":"Soil","value":42,"unit":"%"}`
- an array of gauge objects and numbers: `[{"label":"Soil","value":42}, 17]`
- an object holding the array: `{"gauges":[{"label":"Soil","value":42}]}`

A gauge object has these fields. Only `value` is required.

| Field | Meaning |
|-------|---------|
| `label` | The gauge's name. It is also how `update` finds the gauge, so labels must be unique. Defaults to `gauge-N`. |
| `value` | The reading. A value outside the range is drawn at the end of the range, and its number is shown as it is. |
| `type` | One of the nine types above. Defaults to the `type` option. |
| `min`, `max` | The ends of the range. Default to `default_min` and `default_max`. `max` must be above `min`. |
| `unit` | Written straight after the number, exactly as given: `"%"`, `"C"`, `" MB"`. |
| `warn`, `crit` | Warning and critical when the value is at or above. |
| `warn_low`, `crit_low` | Warning and critical when the value is at or below. |
| `accent` | The fill color: a palette name or `none` for white. Defaults to the `accent` option. |
| `status` | A short note shown beside the number when it fits. |

The bitmap fonts draw printable ASCII only, so other characters in `label`, `unit` and `status` are dropped.

A payload the mode cannot read is refused with an error that names the gauge and the problem, and the gauges stay as they were. At most 64 gauges are held.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `type` | string | Gauge type used when a gauge's payload names none | linear | linear, vlinear, segmented, ring, arc, pie, readout, led, sparkline |
| `show_labels` | bool | Draw each gauge's label | true | true, false |
| `show_values` | bool | Draw each gauge's number, with its unit | true | true, false |
| `label_tier` | string | Largest font tier for labels; auto lets the style choose | auto | auto, small, normal, large, huge, colossal, full |
| `accent` | string | Fill color of a gauge that names none | green | cyan, green, amber, red, white, none |
| `default_min` | float | Range minimum of a gauge that names none | 0 | any number |
| `default_max` | float | Range maximum of a gauge that names none | 100 | any number above `default_min` |
| `columns` | int | Grid columns, or 0 to let the layout choose | 0 | 0 to 64 |
| `rows` | int | Grid rows, or 0 to let the layout choose | 0 | 0 to 64 |
| `tile_gap_px` | int | Gap between gauge tiles in pixels | 1 | 0 to 32 |
| `padding_pct` | int | Inset of the grid from the panel edges, as a percentage | 0 | 0 to 25 |
| `stale_after_s` | int | Seconds a gauge may go without a push before it is marked stale; 0 never does | 0 | 0 or more |

## CLI Examples

A greenhouse node, with a warning when the soil dries out and when the air runs hot:

```sh
cyberhudctl display gauges set '[{"label":"Air","type":"ring","value":27.5,"max":50,"unit":"C","warn":32,"crit":38},{"label":"Soil","type":"linear","value":27,"unit":"%","warn_low":30,"crit_low":15},{"label":"pH","type":"readout","value":7.2,"max":14}]'
```

A solar and battery shed, as rings:

```sh
cyberhudctl display gauges type=ring
cyberhudctl display gauges set '[{"label":"Panel","value":330,"max":600,"unit":"W"},{"label":"Battery","value":24,"unit":"%","warn_low":30,"crit_low":15},{"label":"Inverter","value":18,"unit":"%"}]'
```

A bench power supply, each gauge a different type:

```sh
cyberhudctl display gauges set '[{"label":"Volts","type":"readout","value":11.98,"max":30,"unit":"V"},{"label":"Amps","type":"arc","value":1.4,"max":5,"unit":"A","warn":4,"crit":4.8},{"label":"Output","type":"led","value":1,"max":1,"status":"ON"},{"label":"Heatsink","type":"segmented","value":46,"max":100,"unit":"C","warn":70,"crit":85}]'
```

A microcontroller that pushes each reading as it changes, with the panel flagging a sensor that goes quiet for a minute:

```sh
cyberhudctl display gauges stale_after_s=60
cyberhudctl display gauges update '{"label":"Freezer","type":"readout","value":-18.5,"min":-30,"max":10,"unit":"C","warn":-10}'
cyberhudctl display gauges update '{"label":"Light","type":"sparkline","value":640,"max":1000,"unit":" lx"}'
```

Two columns on a small panel:

```sh
cyberhudctl display gauges columns=2 tile_gap_px=2
```

Labels off, for a very small panel:

```sh
cyberhudctl display gauges show_labels=false
```

## Panel Compatibility

The gauges mode is non-interactive and renders on all six panel capability classes without requiring buttons or any minimum resolution. It has a style for each panel capability and size, so the mode fits the panel it is on.

| Capability | Behavior |
|---|---|
| ColorFast, ColorSlow | The accent colors the fill and the number. Warning turns them amber and critical turns them red. A stale gauge is dimmed. |
| GrayscaleFast, GrayscaleSlow | Gauges draw in white over a dark track. Warning and critical show as ticks and a leading `!` or `!!`. |
| MonoFast, MonoSlow | Gauges draw in white. Bars get an outline so the empty part shows, and rings and arcs show their fill only. Warning and critical show as ticks and a leading `!` or `!!`. |

On slow-refresh panels the mode draws the settled frame. Nothing in it animates.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
