# Cycle

Auto-cycles through configured display modes on one or more regions at a configurable interval. Cycle is a meta-mode — rather than rendering its own content, it runs a background sequencer that advances other modes on a timer. This lets you create rotating displays that automatically showcase multiple modes without manual intervention.

## Quick Start

```sh
cyberhudctl display set 0 cycle
```

With default settings, cycle advances to the next mode on the activating region every 30 seconds, skipping itself to avoid recursion.

## How It Works

The cycle mode runs no background goroutine. It checks a deadline each time its own region renders: once the configured interval has passed since the last advance (or since activation), it:

1. Re-reads the current policy (supporting hot-reload of interval and mode list changes).
2. Determines which regions to cycle — either the configured `regions` list or the region that activated the mode.
3. Advances each region to the next mode, skipping "cycle" itself and any mode not in the configured `modes` list (when specified).

A switch therefore lands on the next render of the region showing cycle, within about a second at the default tick. The sequencer steps modes with the region's next-mode control, which wraps around from the last mode to the first. If a configured mode list is provided, only modes in that list are cycled to — others are skipped during advancement.

The mode renders a static placeholder view ("Cycling modes...") since its primary function is orchestrating other modes rather than producing display content.

## Options

--8<-- "_generated/options/cycle.md"

Configure options via the CLI:

```sh
cyberhudctl display cycle <key>=<value> [<key>=<value> ...]
```

## CLI Examples

Query all current settings:

```sh
cyberhudctl display cycle
```

Set the cycling interval to 1 minute:

```sh
cyberhudctl display cycle interval=1m
```

Cycle only through clock, dashboard, and system modes:

```sh
cyberhudctl display cycle modes=clock,dashboard,system
```

Cycle across multiple regions (main and left-aux):

```sh
cyberhudctl display cycle regions=0,1
```

Combine interval with a mode list:

```sh
cyberhudctl display cycle interval=45s modes=clock,thermal,wifi
```

Clear the mode filter to cycle all available modes:

```sh
cyberhudctl display cycle modes=
```

Switch to cycle mode on a specific region:

```sh
cyberhudctl display set 0 cycle
```

Switch to cycle mode with inline policy:

```sh
cyberhudctl display set 0 cycle interval=20s modes=clock,system
```

## Interval Normalization

The `interval` value is clamped to the range [5s, 10m]:

- Values below 5 seconds are raised to 5s to prevent display thrashing.
- Values above 10 minutes are capped at 10m.
- Zero or negative values default to 30s.

The interval supports any valid Go duration string (e.g., `10s`, `1m30s`, `2m`).

## Mode List Behavior

When `modes` is empty (the default), the sequencer cycles through all modes available on the region, skipping only "cycle" itself.

When `modes` contains specific mode IDs, only those modes are cycled to. If a mode in the list is not available on the region, it is skipped during advancement. Duplicate entries are deduplicated (first occurrence preserved).

## Region Targeting

When `regions` is empty, cycling applies only to the region that activated the cycle mode.

When `regions` contains specific indices (e.g., `0,1,2`), all listed regions are advanced on each tick. This allows a single cycle instance to orchestrate multiple displays simultaneously. The list is capped at 16 entries and deduplicated.

## Panel Compatibility

Cycle mode works on all panels. It does not require input controls. Since cycle is a meta-mode, the display content comes from the modes it switches the regions to. A region running cycle itself shows the fixed text "Cycling modes..." in the panel's plain text style, the same on every capability class; the cycled regions change mode at the configured interval, with no transition animation.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Clock](clock.md) — commonly included in cycle mode lists
- [Dashboard](dashboard.md) — commonly included in cycle mode lists
- [System](system.md) — commonly included in cycle mode lists
- [Thermal](thermal.md) — commonly included in cycle mode lists
- [WiFi](wifi.md) — commonly included in cycle mode lists
<!-- snapshot-gallery:start -->
## Snapshots

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/cycle/mono-fast-128x64-placeholder_0001.png" alt="mono-fast-128x64-placeholder 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





