# Input Bindings

A panel with buttons or a joystick does what you bind it to do. The panel declares the inputs its hardware has. Display modes and the daemon each offer a list of actions. A binding ties one gesture on one input to one action.

Modes know nothing about buttons. The same mode works on a panel with eight inputs, on one with two, and on one with none.

## Inputs

Each panel declares its inputs by an ID that names the control's place on the board, and a label for you to read:

| ID | Typical control |
|----|-----------------|
| `UP`, `DOWN`, `LEFT`, `RIGHT` | Joystick directions |
| `OK` | Joystick press |
| `BUT1` … `BUT4` | Face buttons, in board order |

A panel declares only the inputs it has. Each panel's page under [Getting Started](../getting-started/hardware.md) lists its inputs, and the daemon reports the running panel's:

```sh
cyberhudctl input list
```

## Gestures

Each input recognises three gestures:

| Gesture | What you do |
|---------|-------------|
| `press` | Press and release |
| `long` | Hold for the long-press time (600 ms by default) |
| `double` | Press twice within the double-press time (300 ms by default) |

The daemon waits to tell gestures apart only where you bind more than one on the same input. An input with only `press` bound acts the instant it goes down.

## Actions

A binding's target is one of:

| Target | Effect |
|--------|--------|
| `global:next` | Switch the focused region to its next mode |
| `global:prev` | Switch the focused region to its previous mode |
| `global:pause` | Pause the display; press again to resume |
| `global:switch:<mode>` | Switch the focused region to `<mode>`, if the region allows it |
| `active:<action>` | Run that action on the current mode; nothing happens in a mode without it |
| `modeAction[<n>]` | Run action `n` (from 0) of the current mode |
| `<mode>:<action>` | Run one of that mode's actions, only while it is the current mode |

Modes share action IDs where they do the same thing. For example, every mode with sub-styles offers `next_style`, so `active:next_style` cycles the style of whatever is on screen. An action ID has one label in every mode that offers it.

Each mode lists its actions in order of importance. `modeAction[0]` is the current mode's most important action. For a mode with sub-styles, that action is "Next style". Each mode's page lists its action IDs, which you bind as `active:<action>` or `<mode>:<action>`. The daemon reports every target:

```sh
cyberhudctl input actions
```

A mode decides what its action means from what it is showing, so one binding can do the right thing in every mode.

While the display is paused, any other bound action resumes it first and then runs. So does a command that changes what the display shows. Read-only commands and unbound inputs leave it paused.

## Starting bindings

Until you save bindings for a panel, the daemon uses a starting set built from the panel's inputs:

- `UP` press: previous mode.
- `DOWN` press: next mode.
- Every other input, in the order the panel declares them, presses the current mode's actions in turn: `modeAction[0]`, `modeAction[1]`, and so on.

## Changing bindings

Bind and unbind gestures from `cyberhudctl` or the **input bindings** panel of the web UI. The web UI offers the global actions, each action two or more modes share once for the current mode, the current mode's actions by position, and, under each mode's name, the actions only that mode has. Changes take effect at once. The daemon rejects a binding whose input, gesture, mode or action does not exist, and says which part is wrong.

```sh
cyberhudctl input bindings                          # the live bindings
cyberhudctl input bind BUT1 long global:pause       # hold BUT1 to pause
cyberhudctl input bind OK double global:switch:clock
cyberhudctl input bind BUT2 press active:next_style # next style, in any mode
cyberhudctl input unbind BUT1 long
cyberhudctl input timing long=800 double=250        # gesture timing, in ms
cyberhudctl freeze bindings                         # save to the config file
```

`freeze bindings` writes the live bindings, and the gesture timing, to the config file. `freeze all` includes them.

## Config file

Bindings are saved per panel, so one config file can hold bindings for panels you swap:

```json
{
  "input": {
    "long_press_ms": 600,
    "double_press_ms": 300
  },
  "bindings": {
    "waveshare-1.3hat": {
      "UP":   { "press": "global:prev" },
      "DOWN": { "press": "global:next" },
      "OK":   { "press": "modeAction[0]", "long": "global:pause" },
      "BUT1": { "press": "global:switch:clock" }
    }
  }
}
```

The daemon loads only the running panel's entry. It logs and skips an invalid binding, so one bad entry does not cost the rest.

A USB or Bluetooth keyboard can supply inputs too; see [Keyboard](keyboard.md).

A panel wired by hand can override or add input pins by input ID with `display.inputs`, or with the `-inputs` flag:

```json
{ "display": { "inputs": { "UP": "GPIO21", "BUT1": "GPIO5" } } }
```
