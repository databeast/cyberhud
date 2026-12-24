# CLI Reference

`cyberhudctl` is the command-line client for controlling the CyberHUD daemon (`cyberhudd`). It communicates over a Unix socket using a line-oriented text protocol.

## Connection

```bash
cyberhudctl [flags] <command>
```

| Flag | Default | Description |
|------|---------|-------------|
| `-socket` | `/run/cyberhudd/console.sock` | Path to the cyberhudd Unix socket |
| `-timeout` | `2s` | Socket read/write timeout |

## Region Addressing

CyberHUD organizes displays into **surfaces**, each corresponding to a physical screen. Every surface has a name and a numeric index. Commands that operate on a specific display accept a **region identifier** to target a surface.

### `<surface>.<index>` Notation

The canonical form for addressing a region uses dot-separated notation:

```
<surface>.<index>
```

- **surface** — a lowercase name matching the pattern `[a-z][a-z0-9-]*` (e.g., `main`, `left-aux`, `right-aux`)
- **index** — a non-negative integer (e.g., `0`, `1`, `2`)

Examples:

| Region ID | Meaning |
|-----------|---------|
| `main.0` | Primary display, index 0 |
| `left-aux.0` | Left auxiliary display, index 0 |
| `right-aux.0` | Right auxiliary display, index 0 |

### Bare Integer Addressing

As a shorthand, you can reference a region by its **coordinator index** alone — a bare non-negative integer:

| Region ID | Equivalent |
|-----------|------------|
| `0` | Coordinator panel at index 0 |
| `1` | Coordinator panel at index 1 |
| `2` | Coordinator panel at index 2 |

Bare integer addressing resolves to the coordinator panel at that index. Use `cyberhudctl display regions` to see which surfaces map to which indices.

### Discovering Available Regions

```bash
cyberhudctl display regions
```

This lists all configured regions with their IDs, current modes and available modes. If you reference a non-existent region, the daemon responds with an error indicating the region is not configured and lists available regions.

---

## System Commands

### `status`

Query the overall daemon status.

```bash
cyberhudctl status
```

Returns an `OK` response with system state information.

---

## GPIO Commands

These commands interact with the GPIO subsystem for reading and writing individual pins.

### `gpio status`

Query the overall GPIO subsystem status.

```bash
cyberhudctl gpio status
```

Returns status information about the GPIO hardware state.

### `gpio pins`

List all configured GPIO pins.

```bash
cyberhudctl gpio pins
```

Returns the set of GPIO pins known to the daemon, including their current assignments.

### `gpio set <pin> <0|1>`

Set a GPIO output pin to a specified level.

```bash
cyberhudctl gpio set <pin> <0|1>
```

- **pin** — integer pin number
- **0|1** — output level (0 = low, 1 = high)

**Example:**

```bash
# Set pin 25 high
cyberhudctl gpio set 25 1

# Set pin 25 low
cyberhudctl gpio set 25 0
```

### `gpio in <pin>`

Read the current input level of a GPIO pin.

```bash
cyberhudctl gpio in <pin>
```

- **pin** — integer pin number

**Example:**

```bash
# Read the level of pin 17
cyberhudctl gpio in 17
```

---

## STEMMA Commands

These commands query the STEMMA QT / QWIIC I2C sensor subsystem.

### `stemma status`

Query the STEMMA subsystem status.

```bash
cyberhudctl stemma status
```

Returns information about detected STEMMA QT / QWIIC devices on the configured I2C buses.

---

## Display Region Commands

These commands query information about the display system without modifying state.

### `display regions`

List all configured display regions.

```bash
cyberhudctl display regions
```

Returns each region's ID (with its alias, if any), current mode, and available modes.

### `display status`

Query the current display state. (`display list` is accepted as a synonym.)

```bash
cyberhudctl display status
```

Returns status information for all active display regions.

### `display modes`

List all available display modes.

```bash
cyberhudctl display modes
```

Returns the set of display modes registered in the mode catalog that can be assigned to regions.

### `display geometry`

```bash
cyberhudctl display geometry
```

Returns each region's bounds in the virtual display and the virtual display's size.

### `display screens`

```bash
cyberhudctl display screens
```

Returns the physical screens and their sizes, with the orientations the daemon accepts.

### `display presets`

```bash
cyberhudctl display presets
```

Lists the layout presets that `display layout` accepts.


---

## Display Control Commands

These commands modify display state — switching modes, updating policy, and cycling through modes on a specific region.

### `display layout <screen> <preset>`

Replace a screen's regions with a layout preset (for example `2-horizontal`). The first new region keeps the old first region's mode. `1-full` undoes any split: the screen goes back to its single region.

```bash
cyberhudctl display layout main 2-horizontal
```

Replies `OK screen=<screen> layout=<preset>`. Save the result with `freeze layout`.

### `display orientation <screen|region> <orientation>`

Turn a whole screen or one region. The orientations are `normal`, `cw`, `flip` and `ccw`.

```bash
cyberhudctl display orientation main flip
cyberhudctl display orientation main.1 cw
```

A region turns at once (`OK region=<id> orientation=<o>`); save it with `freeze layout`. A screen change that swaps width and height cannot apply live: the reply is `OK screen=<name> pending=<o> restart=required`, and the new orientation takes effect after `freeze orientation` and a daemon restart. Other screen changes reply `OK screen=<name> orientation=<o>`.

### `display set <region> <mode> [key=value ...]`

Switch the specified region to a new display mode. Optionally pass inline policy key=value pairs to configure the mode at switch time.

```bash
cyberhudctl display set <region> <mode> [key=value ...]
```

- **region** — target region using `<surface>.<index>` notation or a bare integer
- **mode** — the mode ID to switch to (e.g., `clock`, `attract_plasma`)
- **key=value** — zero or more policy parameters applied to the new mode

The mode must not be empty. If inline policy keys are provided, they are applied immediately after the mode switch.

**Examples:**

```bash
# Switch main.0 to the clock mode
cyberhudctl display set 0 clock

# Switch to attract_bokeh with inline policy
cyberhudctl display set 0 attract_bokeh speed=2.0 density=0.8

# Using bare integer addressing
cyberhudctl display set 0 thermal
```

### `display config <region> [key=value ...]`

Update policy fields on the currently active mode for a region without switching modes. When called with no key=value pairs, queries the current policy state.

```bash
cyberhudctl display config <region> [key=value ...]
```

- **region** — target region using `<surface>.<index>` notation or a bare integer
- **key=value** — zero or more policy parameters to set on the active mode

**Examples:**

```bash
# Update policy on the currently active mode for main.0
cyberhudctl display config main.0 speed=1.5

# Set multiple policy fields at once
cyberhudctl display config left-aux.0 substyle=compact

# Query current policy (no key=value pairs)
cyberhudctl display config main.0
```

### `display next <region>`

Cycle to the next available mode on the specified region. Wraps around from the last mode to the first.

```bash
cyberhudctl display next <region>
```

- **region** — target region using `<surface>.<index>` notation or a bare integer

**Example:**

```bash
# Advance main.0 to the next mode in the cycle
cyberhudctl display next main.0

# Using bare integer addressing
cyberhudctl display next 0
```

### `display prev <region>`

Cycle to the previous available mode on the specified region. Wraps around from the first mode to the last.

```bash
cyberhudctl display prev <region>
```

- **region** — target region using `<surface>.<index>` notation or a bare integer

**Example:**

```bash
# Move main.0 to the previous mode in the cycle
cyberhudctl display prev main.0

# Using bare integer addressing
cyberhudctl display prev 0
```

---

## Policy Commands

These commands query and inspect mode policy state.

### `display policy <mode|region>`

Query the current policy for a specific mode or region. When given a mode ID, returns that mode's policy fields. When given a region identifier, returns the policy for the mode currently active on that region.

```bash
cyberhudctl display policy <mode|region>
```

- **mode|region** — a mode ID (e.g., `attract_bokeh`) or a region identifier (e.g., `main.0`, `0`)

**Examples:**

```bash
# Query policy for the attract_bokeh mode
cyberhudctl display policy attract_bokeh

# Query policy for the mode active on main.0
cyberhudctl display policy main.0
```

### `policy dump`

Dump all mode policies currently held by the daemon. Returns the full set of per-mode policy snapshots.

```bash
cyberhudctl policy dump
```

**Example:**

```bash
# View all mode policies
cyberhudctl policy dump
```

### `config dump`

Dump the daemon's runtime configuration (the resolved result of the command-line flags and the config file) as JSON. It is a protocol command with no `cyberhudctl` shortcut, so send it with `raw`:

```bash
cyberhudctl raw config dump
```

The daemon answers `ERR` when it has no runtime configuration to report.

---

## Local Commands

### `list-panels`

Print the panel names the daemon's `-panel` flag accepts. It runs inside `cyberhudctl` and needs no daemon or socket.

```bash
cyberhudctl list-panels
```

---

## Advanced Commands

### `help modes`

Query mode command metadata from the daemon. Returns structured information about each registered mode command, including its verb, usage pattern, summary, scope, and available policy options with types and defaults.

```bash
cyberhudctl help modes
```

The output is formatted as a human-readable list of mode commands with their options:

```
Mode Commands:
- ticker (Ticker, scope=global)
  Scrolling text ticker display
  usage: display ticker set <text>
  options:
    - speed (float, default=1.0): Scroll speed multiplier
    - font_size (int, default=16): Font size in pixels
```

**Example:**

```bash
# List all mode commands and their options
cyberhudctl help modes
```

### `raw <line...>`

Send a raw protocol line directly to the daemon without any client-side parsing or validation. Intended for debugging and development.

```bash
cyberhudctl raw <line...>
```

- **line** — one or more arguments joined with spaces and sent verbatim to the daemon

**Example:**

```bash
# Send an arbitrary protocol line
cyberhudctl raw display set main.0 clock
```

### Mode-Specific Commands: `display <mode> [args...]`

Any unrecognized `display` subcommand is treated as a mode-specific command. The mode ID and all subsequent arguments are forwarded to the daemon as a single protocol line:

```bash
cyberhudctl display <mode> [args...]
```

This enables mode-registered commands. For example, the ticker mode registers a `set` subcommand and the image mode registers `set` and `clear`:

```bash
# Set ticker text
cyberhudctl display ticker set "Hello World"

# Set an image
cyberhudctl display image set file /path/to/image.png

# Clear the image
cyberhudctl display image clear
```

Mode commands are documented on each mode's individual page. Use `cyberhudctl help modes` to discover available mode commands and their options.


---

## Persistence Commands

These commands persist runtime state to disk. They are executed daemon-side: the CLI sends the command and the daemon writes to its configuration file. The daemon answers `ERR config path not configured` when it was started without a config file.

### `freeze`

Without an argument, `freeze` is the same as `freeze policy`.

```bash
cyberhudctl freeze
```

Besides `policy` and `bindings` (below), `freeze layout` saves the screen layouts with each region's mode, `freeze orientation` saves the orientations, and `freeze all` saves every one of them in one write.

### `freeze policy`

Persist all mode policies to the config file.

```bash
cyberhudctl freeze policy
```

Saves every mode's current policy state (key=value fields) to the `policies` section of the JSON config. On next startup, the daemon restores these saved policies automatically.

### `freeze bindings`

Persist the running panel's input bindings and gesture timing to the config file.

```bash
cyberhudctl freeze bindings
```

Writes the live bindings to `bindings.<panel>`, keeping other panels' entries, and the gesture timing to `input`. `freeze all` includes them.

---

## Input Commands

These commands read and change what the running panel's inputs do. See [Input Bindings](../configuration/input-bindings.md) for targets and gestures.

### `input list`

The running panel's inputs, as JSON: each input's ID and label.

### `input actions`

Every target a binding can name, as JSON: the global actions, each action two or more modes share once for the current mode (`active:<action>`), the current mode's actions by position (`modeAction[<n>]`), and each mode's actions in order (`<mode>:<action>`).

### `input bindings`

The live bindings, as JSON: input, gesture and target for each, and the gestures a binding can use.

### `input bind <input> <press|long|double> <target>`

Bind one gesture on one input to a target. The daemon rejects an input the panel lacks, an unknown gesture, mode or action, and says which part is wrong.

```bash
# Hold BUT1 to pause the display
cyberhudctl input bind BUT1 long global:pause

# Double-press the joystick to switch to the clock
cyberhudctl input bind OK double global:switch:clock

# Press BUT2 for the current mode's second action
cyberhudctl input bind BUT2 press 'modeAction[1]'
```

### `input unbind <input> <press|long|double>`

Remove one binding.

### `input timing [long=<ms>] [double=<ms>]`

Query or set the long-press and double-press times, in milliseconds.

---

## Keyboard Commands

These commands work only when the daemon runs with the keyboard enabled (`-keyboard`, or `keyboard.enabled` in the config). See [Keyboard](../configuration/keyboard.md).

### `keyboard [status]`

Whether the keyboards are grabbed, the key names of the grab chord, and each open keyboard, as JSON.

### `keyboard grab`

Take every keyboard exclusively. Configured keys then act as inputs.

### `keyboard release`

Give the keyboards back to the host.

### `keyboard toggle`

Grab the keyboards if they are released, or release them if they are grabbed.

---

## Multi-Command Syntax

`cyberhudctl` supports sending multiple explicit commands in a single invocation by separating them with standalone semicolons (` ; `). Each command is parsed the same way it is in a single-command invocation, and the commands execute sequentially, each over its own socket connection.

### Syntax

```bash
cyberhudctl [flags] <cmd1> ';' <cmd2> ';' <cmd3> ...
```

Each `;` must be a standalone argument — shell quoting or escaping is typically needed:

```bash
# Using shell quoting to prevent semicolons from being interpreted by the shell
cyberhudctl display set main.0 clock ';' status
```

### Examples

```bash
# Query system status, then set a mode explicitly
cyberhudctl status ';' display set main.0 clock

# Advance a region and then check policy
cyberhudctl display next main.0 ';' display policy main.0

# Use bare integer addressing explicitly
cyberhudctl display set 0 clock ';' display policy 0
```

### Execution Behavior

- Commands execute sequentially over a single socket connection.
- If any command returns an error response, execution stops immediately and the error is reported.
- There is no client-side region context or command rewriting.
- All successful responses are printed in order after execution completes.
