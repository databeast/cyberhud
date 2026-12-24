# Cycle

Cycle rotates your screens through a set of display modes on a timer. It draws nothing of its own. It moves each region it controls from one real display mode to the next, so the clock gives way to the thermal view, then the system view, then back to the clock.

Three ideas cover everything it does:

- **A loop.** The list of modes to rotate through, in order.
- **Pages.** When cycle runs on several regions, they share one loop and each shows a different mode of it. One step moves every region on to the next page.
- **Scenes.** Named loops you define, such as `day` and `night`, which you can switch between from the console, the web UI or a button.

## Quick Start

```sh
cyberhudctl display set 0 cycle
```

Region 0 goes straight to the first mode it may show, then moves to the next every 30 seconds, and never lands on cycle itself. To stop, switch the region to anything else (`cyberhudctl display set 0 clock`).

Choose the modes and the pace with options:

```sh
cyberhudctl display cycle modes=clock,thermal,system interval=20s
```

Options apply at once, so you can change them while the cycle runs.

## Loops and pages

The loop is the list in `modes`, in the order you give it. Leave `modes` empty and the loop is every mode the cycled regions may show, except cycle itself and the few modes the catalog keeps out of cycling.

With one region the loop is simple: the region shows mode 1, then 2, then 3, and wraps back to 1.

With several regions, the loop is shared. Each region takes the next mode after the region before it, and one step turns a whole page. With the loop `1 2 3 4 5 6`:

| Regions cycled | Page 1 | Page 2 | Page 3 |
| --- | --- | --- | --- |
| 1 | 1 | 2 | 3 (and so on to 6, then 1) |
| 2 | 1, 2 | 3, 4 | 5, 6 |
| 3 | 1, 2, 3 | 4, 5, 6 | 1, 2, 3 |

The regions are ordered: the region the cycle runs on takes the first mode of each page, then the regions in `regions`, in the order you list them.

When the modes do not divide evenly into pages, the last page wraps around so that no screen sits idle. With five modes on two regions the pages are 1-2, 3-4, 5-1, 2-3, 4-5, and so on.

Two rules keep screens from repeating or showing something they cannot:

- Two cycled regions never show the same mode, unless the loop has fewer modes than there are regions.
- A region can only show the modes its layout allows. If a region may not show the mode its slot lands on, it takes the next mode in the loop that it may show and that is not already on the page.

If the loop holds no more modes than there are regions, every page is the same and nothing visibly rotates. Add modes to the loop to get movement.

## Example: two screens, one rotation

A panel with two screens (regions 0 and 1), showing six modes between them:

```sh
cyberhudctl display set 0 cycle
cyberhudctl display cycle regions=1 modes=clock,thermal,system,storage,wifi,load interval=30s
```

Both screens change together every 30 seconds: clock and thermal, then system and storage, then wifi and load, then back to the start. Region 0 is the one running cycle, so it gets the first mode of each pair.

To cycle a region, run cycle on that region. Cycle always rotates the region it runs on, because a cycle that only drove other regions would leave its own screen showing a placeholder and nothing else.

## Scenes

A scene is a named loop: a list of modes and, if you like, its own interval. You might keep a `day` scene with a busy overview and a `night` scene that is just a dim clock on a long interval.

The `modes` and `interval` options are the **default** scene, always available under the name `default`. Scenes you add are extra loops beside it.

### Defining scenes

From the console, one scene at a time:

```sh
cyberhudctl display cycle scene add day modes=system,thermal,storage,wifi interval=20s
cyberhudctl display cycle scene add night modes=clock interval=5m
cyberhudctl display cycle scene list
cyberhudctl display cycle scene remove night
```

Adding a scene that already exists replaces it. A scene without `interval` uses the `interval` option.

Or all at once with the `scenes` option, which holds the whole list as a single value:

```sh
cyberhudctl display cycle "scenes=day:system,thermal,storage,wifi@20s;night:clock@5m"
```

The format is `name:mode,mode,...@interval`, with scenes separated by `;`. The `@interval` part is optional. Setting `scenes` replaces every scene, so use it to rewrite the whole list. The command is refused, and nothing changes, if a scene names an unknown mode, holds `cycle`, has a bad name or has an interval under 5 seconds.

Scene names use letters, digits, `-` and `_`, and cannot be `default`. At most 32 scenes can be defined. A scene's mode list follows the same rules as `modes`, including the page rules above.

### Choosing a scene

```sh
cyberhudctl display cycle scene=night      # or: scene use night
cyberhudctl display cycle scene=default    # back to modes and interval
```

Choosing a scene restarts the cycle on that scene's first page and uses its interval from then on. You cannot choose a scene that is not defined. If you remove the active scene, the cycle falls back to the default one.

### In the web UI

Open the cycle card and use the options form:

1. Type the scenes into the **scenes** field in the format above, for example `day:system,thermal@20s;night:clock@5m`.
2. Type a scene name (or `default`) into the **scene** field to make it active.
3. Press **apply options**. Both change together, so you can define a scene and switch to it in one go.
4. Use **save to config** (or `freeze policy`) to keep it across restarts.

The card also lists the cycle's actions, so you can see what to bind to a button.

### In the config file

Scenes are saved in the same text form as the option:

```json
"cycle": {
  "scene": "night",
  "scenes": "day:system,thermal,storage,wifi@20s;night:clock@5m"
}
```

## Controlling the cycle by hand

Cycle has four actions, which you can bind to any input like those of other modes:

| Action | Effect |
| --- | --- |
| `next_style` | Turn to the next page now, and restart the interval. |
| `prev_style` | Turn back one page. |
| `next_scene` | Switch to the next scene, in the order you defined them (`default` comes first), starting on its first page. |
| `prev_scene` | The previous scene. |

```sh
cyberhudctl input bind BUT1 press active:next_style     # next page
cyberhudctl input bind BUT2 press active:next_scene     # next scene
cyberhudctl freeze bindings
```

These work from any cycled region, whatever it is showing. Most display modes use `next_style` to step through their own look; on a cycled region it turns the cycle's page instead, so the same button works on whichever mode the cycle has put on screen. Every other action still goes to the mode on screen.

Bind these actions by name, as above. The positional form `modeAction[0]` means the first action of the mode on screen, which is a thermal or clock action, not the cycle's, unless that mode happens to offer `next_style` first.

`next_scene` and `prev_scene` do nothing until at least one scene is defined.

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

Also cycle region 1, which then shows the next mode of the loop beside region 0:

```sh
cyberhudctl display cycle regions=1
```

Clear the mode list to cycle every mode the regions may show:

```sh
cyberhudctl display cycle modes=
```

Switch region 0 to cycle with the options in one command:

```sh
cyberhudctl display set 0 cycle interval=20s modes=clock,system
```

## Reference

### Interval

The `interval` value is clamped to the range [5s, 10m]:

- Values below 5 seconds are raised to 5s to prevent display thrashing.
- Values above 10 minutes are capped at 10m.
- Zero or negative values default to 30s.

It takes any Go duration string (`10s`, `1m30s`, `2m`). A scene's own interval follows the same limits. The interval restarts whenever the page turns, by timer or by hand.

### Mode list

A mode that none of the cycled regions may show is dropped from the loop. Duplicates are removed, keeping the first. An unknown mode ID in `modes` is accepted at the console but never shows, so check the spelling with `cyberhudctl display modes`.

### Regions

`regions` lists the other regions to cycle, by index. It holds up to 16 entries, duplicates are removed, listing the cycle's own region changes nothing, and a region that does not exist is skipped.

### What ends a cycle

The cycle runs for as long as nothing else takes the region it runs on. Switching that region to another mode ends the cycle on every region it controls, whether you do it from the console, the menu, a bound input or a layout change. The other regions stay on whatever they last showed.

Switching one of the other regions by hand does not end the cycle. The next page replaces what you chose. To take a region out of the cycle, remove it from `regions`.

If two cycles run on different regions and both list a third region, they fight over it. Keep each region under one cycle.

## How It Works

Activating cycle on a region installs a small sequencer on that region. It keeps time on the region's own clock, checking the deadline each time the region renders, so it uses no thread of its own and a paused display does not advance. The first frame moves the region off its "Cycling modes..." placeholder onto the first mode of the loop, and from then on the cycle is the sequencer's: the cycle mode's own screen is no longer showing. Each page change is an ordinary mode switch on every cycled region, so each mode starts up and restores its saved options exactly as if you had switched to it yourself.

The sequencer reads the policy every time, so changes to `modes`, `interval`, `regions` and `scene` apply on the next check. A changed scene restarts on its first page at once.

## Panel Compatibility

Cycle works on all panels and needs no input controls, though buttons make `next_style` and `next_scene` useful. The display content comes from the modes the cycle switches to. The cycle's own region shows the fixed text "Cycling modes..." in the panel's plain text style, the same on every capability class, for the first frame only. Mode changes happen with no transition animation. When none of the cycled regions may show any mode of the loop, the placeholder stays up.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Input Bindings](../configuration/input-bindings.md) — binding `next_style` and `next_scene` to buttons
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
