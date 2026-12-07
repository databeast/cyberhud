# Load

The processes straining the system right now, and why. Built for a box whose only screen is the cyberHUD panel: a healthy machine shows a quiet panel, and a misbehaving process stands out.

## Quick Start

```sh
cyberhudctl display set 0 load
```

## How It Works

The layout starts from the centre of the panel, where the eye lands first:

- **Under strain**, the most severe entry sits dead centre, large: its name on one line and what it is straining one size smaller beneath. The other entries surround it, alternating below and above in order of severity, each ring out from the centre one font size smaller. Entries that do not fit are left off; those are always the least severe.
- **On a healthy box**, nothing is straining, and the centre shows the whole machine's CPU load, large and calm (e.g. `12%` over a small `CPU`).

A band along the top edge always shows the whole machine's CPU load over the last minute as a filled graph, newest at the right, colored by sustained load. While the whole machine has been above 75% busy for several seconds, the graph slowly pulses (on fast-refresh panels) so a struggling box draws the eye; a calm box stays still. On panels too small for any text (narrow strips such as 32×128, and LED matrices), the whole panel becomes that bar: its length is the current load and its color the sustained load. It fills bottom-to-top on panels taller than they are wide.

Each entry names **what** is straining the system, then **why**:

- **What**: a command name. Processes sharing a name are one entry with a count, so three browser processes read as `chromium x3`. Unrelated programs that share a name (for example several `python3` scripts) are merged too.
- **Why**: the resource it is straining and how much, e.g. `CPU 180%`. CPU is measured per core: 100% is one core kept fully busy, so a single runaway thread reads 100% and a multi-threaded process can read more. Text is sized to fit, never cut short with "...": an entry that does not fit steps down a size, and at the smallest size shows only its name, with its color carrying the severity.

The mode reads every process in `/proc` once a second, in the background.

- **Joining and leaving.** An entry joins the list once it uses 5% of a core, and stops straining when it falls below 3%; the gap keeps an entry near the line from blinking in and out. After it stops, it stays for 5 seconds, dimmed, so a brief strain is still readable.
- **Shown values** are smoothed with a 1-second time constant: responsive, without flickering.
- **Severity** comes from a slower average (10-second time constant) and decides color and order. A one-second burst shows its number but stays calm-colored; a load held for several seconds turns amber, then red at one full core sustained. The bar's color works the same way for the whole machine.
- **Order** is most severe first. An entry moves above the one over it only when its severity is clearly higher, so near-equal entries keep their places. When the panel cannot fit every entry, the least severe are left off.

Load is a difference between two readings, so for the first second after the mode activates it shows "(no data)". On non-Linux hosts there is no process table and the mode shows "(no data)".

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| style | string | Visual presentation style | | registered style name |
| font | string | Font selection | auto | registered font ID or auto |

The mode has one look. Styles are per panel, named `<capability>-<W>x<H>` (e.g. `color-fast-240x240`). Leaving `style` empty lets the mode pick the best style for the panel.

Configure options via the CLI:

```sh
cyberhudctl display load style=<value> font=<value>
```

## CLI Examples

Activate the load mode on the main region:

```sh
cyberhudctl display set 0 load
```

Use a smaller font to fit more entries:

```sh
cyberhudctl display load font=ascii-5x7
```

Query current load mode settings:

```sh
cyberhudctl display load
```

## Panel Compatibility

The load mode is non-interactive and works on every panel the system mode supports.

| Capability | Behavior |
|---|---|
| ColorFast / ColorSlow | Entries and the load bar colored by severity: green when calm, amber as load is sustained, red at a full core sustained; leaving entries dimmed |
| GrayscaleFast / GrayscaleSlow | White entries, leaving entries dimmed; order and the "why" column carry severity |
| MonoFast / MonoSlow | White entries; order and the "why" column carry severity |

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [CPU](cpu.md): live per-core CPU load
- [System](system.md): host identity, uptime, and addresses
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands
