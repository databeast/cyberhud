# Schema Reference

This page documents the complete JSON configuration schema for the CyberHUD daemon. All fields are derived from the `fileConfig` and `fileDisplayConfig` Go structs in `internal/cyberhudd/config.go`. A panel is needed via `display.panel` or `-panel` for the daemon to drive a display; without one it runs headless. Other fields are optional.

## Complete Schema

```json
{
  "socket": "/run/cyberhudd/console.sock",
  "i2c": "/dev/i2c-1",
  "scan": "2s",
  "policies": {},
  "display": {
    "panel": "waveshare-1.3hat",
    "disabled": false,
    "disable_input": false,
    "ppi": 0,
    "orientation": {},
    "layout": {},
    "rotate": false,
    "width": 0,
    "height": 0,
    "madctl": "",
    "x_offset": 0,
    "y_offset": 0,
    "dc": "",
    "rst": "",
    "bl": "",
    "busy": "",
    "inputs": {}
  },
  "input": {
    "long_press_ms": 600,
    "double_press_ms": 300
  },
  "bindings": {},
  "keyboard": {
    "enabled": false,
    "grab_on_start": false,
    "grab_chord": ["KEY_LEFTCTRL", "KEY_LEFTALT", "KEY_G"],
    "keys": []
  }
}
```

## Top-Level Fields (`fileConfig`)

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `socket` | Socket | string | yes | Unix domain socket path for the console protocol. When omitted, the daemon uses the default path (`/run/cyberhudd/console.sock`). |
| `i2c` | I2C | string | yes | Comma-separated list of I2C device paths to scan for STEMMA QT / QWIIC devices (e.g., `"/dev/i2c-1"` or `"/dev/i2c-1,/dev/i2c-3"`). |
| `scan` | Scan | string | yes | I2C scan interval in Go duration format (e.g., `"2s"`, `"500ms"`, `"100ms"`). Controls how often the daemon re-scans I2C buses for connected STEMMA sensors. |
| `policies` | Policies | map[string]json.RawMessage | yes | Per-mode policy snapshots. Keys are mode IDs (e.g., `"ticker"`, `"attract_bokeh"`), values are JSON objects containing mode-specific policy fields. Populated by the `cyberhudctl freeze policy` command and loaded at daemon startup. |
| `display` | Display | fileDisplayConfig | yes | Display hardware and GPIO configuration object. See [Display Object Fields](#display-object-fields-filedisplayconfig) below. |
| `input` | Input | *fileInputConfig | yes | Gesture timing. See [Input Timing Fields](#input-timing-fields-fileinputconfig) below. Written by `cyberhudctl freeze bindings`. |
| `bindings` | Bindings | map[string]inputbindings.FileTable | yes | Input bindings, keyed by panel name, then input ID, then gesture (`press`, `long`, `double`), with the target as the value (e.g. `{"waveshare-1.3hat": {"UP": {"press": "global:prev"}}}`). Only the running panel's entry is loaded; invalid entries are logged and skipped. When the running panel has no entry, the starting bindings apply. Written by `cyberhudctl freeze bindings`. See [Input Bindings](input-bindings.md). |
| `keyboard` | Keyboard | *fileKeyboardConfig | yes | Optional USB or Bluetooth keyboard input. See [Keyboard Fields](#keyboard-fields-filekeyboardconfig) below and [Keyboard](keyboard.md). |

## Display Object Fields (`fileDisplayConfig`)

These fields appear inside the `"display"` object and configure the panel hardware, orientation, and GPIO pin assignments.

### Panel and Mode Fields

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `panel` | Profile | string | if `-panel` is set | Panel profile name identifying the display hardware (e.g., `"waveshare-1.3hat"`, `"st7789-320x240"`). There is no default or auto-detection. The Go field is named `Profile` but the JSON key is `panel`. |
| `disabled` | Disabled | *bool | yes | When `true`, the daemon skips all display initialization and runs in headless mode. Omit or set `false` for normal operation. |
| `disable_input` | DisableInput | *bool | yes | When `true`, disables input handling even if the panel declares inputs. Useful for headless or kiosk deployments. |
| `ppi` | PPI | *float64 | yes | Pixels-per-inch override for this deployment. When omitted or zero, the panel-level PPI is used. Affects font sizing and layout calculations. |

### Screen Orientation Fields

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `orientation` | Orientation | map[string]string | yes | Per-screen orientation overrides. Keys are screen names (e.g., `"main"`, `"left-aux"`, `"right-aux"`). Valid values are orientation strings: `"normal"` (no rotation), `"flip"` (180°), `"cw"` (90° clockwise), `"ccw"` (90° counter-clockwise). A plain string applies to every screen. A panel with hardware register values for an orientation uses them; any other panel is rotated in software, so every orientation works on every panel. `cw` and `ccw` swap the screen's width and height. Set live with `cyberhudctl display orientation <screen> <orientation>` or the web UI; written by `cyberhudctl freeze orientation`, which also removes the `layout` entry of any screen whose width and height swap. |
| `rotate` | Rotate | *bool | yes | Legacy rotation flag. When `true`, applies 180° rotation to the display. Prefer `orientation` for new configurations as it supports per-screen control. |

### Region Layout Fields

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `layout` | Layout | map[string][]region.SliceConfig | yes | Slices screens into regions. Keys are screen names (see `cyberhudctl display screens`); each value lists that screen's regions in index order, so the first entry is `<screen>.0`. A screen without an entry keeps its single default region. A screen whose entry is invalid (overlapping, out of bounds, unknown mode, bad alias) keeps its default region and the daemon logs why. Written by `cyberhudctl freeze layout`. |

Each region entry in a `layout` list has these fields. Coordinates are pixels relative to the screen's top-left corner, after orientation is applied.

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `x` | X | int | no | Left edge of the region. |
| `y` | Y | int | no | Top edge of the region. |
| `w` | W | int | no | Width of the region, at least 1. |
| `h` | H | int | no | Height of the region, at least 1. |
| `alias` | Alias | string | yes | Extra name for the region, usable anywhere a region ID is accepted. Must match `[a-z][a-z0-9-]*`, be at most 64 characters, be unique across the panel, and not be a screen name. |
| `mode` | Mode | string | yes | Mode the region starts in. When the first region has none, it starts in the panel's default mode; any other region without one starts blank. |
| `modes` | Modes | []string | yes | Modes the region may use. When omitted, the region allows the same modes as the screen's default region. |
| `orientation` | Orientation | string | yes | Turns the region's content within its rectangle: `"flip"` (180°), `"cw"` (90° clockwise) or `"ccw"` (90° counter-clockwise). With `cw` or `ccw` the mode lays out for the swapped shape, so a 200×100 region shows a 100×200 layout turned on its side. Omitted means normal. Set live with `cyberhudctl display orientation <region> <orientation>` or the web UI. |

### Geometry Override Fields

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `width` | Width | *int | yes | Display width override in pixels. When omitted, the panel default resolution is used. |
| `height` | Height | *int | yes | Display height override in pixels. When omitted, the panel default resolution is used. |
| `madctl` | MADCTL | string | yes | Memory Access Data Control (MADCTL) register value override as a hex string. Controls display memory read/write direction. Empty string uses the panel default. |
| `x_offset` | XOffset | *int | yes | Horizontal pixel offset applied to the display framebuffer. Used to correct for panels where the visible area is offset within the controller's memory. When omitted, the panel default is used. |
| `y_offset` | YOffset | *int | yes | Vertical pixel offset applied to the display framebuffer. Used to correct for panels where the visible area is offset within the controller's memory. When omitted, the panel default is used. |

### GPIO Pin Fields

All GPIO pin fields accept a GPIO pin identifier string (e.g., `"GPIO25"`). An empty string means the field is unset and the panel default pin assignment is used. Set to `"none"` to explicitly disable a pin.

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `dc` | DC | string | yes | Data/Command GPIO pin for SPI communication. Required for SPI-based displays to distinguish between data and command bytes. |
| `rst` | RST | string | yes | Hardware reset GPIO pin. Used to perform a hardware reset of the display controller on startup. |
| `bl` | BL | string | yes | Backlight control GPIO pin. Set to `"none"` to disable backlight control on panels without PWM backlight. |
| `busy` | Busy | string | yes | Busy/wait GPIO pin used by e-ink displays to signal when a refresh operation is in progress. |

### Input Pin Fields

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `inputs` | Inputs | map[string]string | yes | Overrides or adds the panel's input pins, keyed by input ID (`UP`, `DOWN`, `LEFT`, `RIGHT`, `OK`, `BUT1` … or a panel's own ID), with a GPIO pin name as the value (e.g. `{"UP": "GPIO21", "BUT1": "GPIO5"}`). An ID the panel does not declare is added. The `-inputs` flag (`UP=GPIO21,BUT1=GPIO5`) overrides it. |

## Input Timing Fields (`fileInputConfig`)

These fields appear inside the top-level `"input"` object.

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `long_press_ms` | LongPressMS | *int | yes | How long an input must be held to be a long press, in milliseconds. Default 600. |
| `double_press_ms` | DoublePressMS | *int | yes | How soon after the first release a second press must come to be a double press, in milliseconds. Default 300. |

## Keyboard Fields (`fileKeyboardConfig`)

These fields appear inside the top-level `"keyboard"` object. The daemon's user must be in the `input` group. See [Keyboard](keyboard.md).

| JSON Key | Go Field | Go Type | Optional | Description |
|----------|----------|---------|----------|-------------|
| `enabled` | Enabled | *bool | yes | Read USB and Bluetooth keyboards. The `-keyboard` flag overrides it. Default `false`. |
| `grab_on_start` | GrabOnStart | *bool | yes | Start with the keyboards grabbed (held exclusively). The `-keyboard-grab` flag overrides it. Default `false`. |
| `grab_chord` | GrabChord | []string | yes | Key names that toggle the grab when held together. Default `["KEY_LEFTCTRL", "KEY_LEFTALT", "KEY_G"]`. |
| `keys` | Keys | []string | yes | Key names that are inputs, which you bind like a panel's buttons (e.g. `["KEY_UP", "KEY_DOWN", "KEY_ENTER"]`). A key not listed is not an input. |

## Default Value Conventions

- **Omitted fields**: Use the panel default or zero value. All fields carry `omitempty` in their JSON struct tags, so omitting a field is the standard way to accept defaults.
- **Empty string (`""`)**: For string fields, treated as unset; the panel default is used.
- **`nil` pointer**: For `*bool`, `*int`, and `*float64` fields, an omitted value results in a nil pointer, meaning "no config override." The panel default applies.
- **`false` for `*bool` fields**: Explicitly disables the feature (e.g., `"disabled": false` keeps the display active).

These conventions allow partial overrides — you only need to specify the fields you want to change from the panel defaults.

## Example: Minimal Config

```json
{
  "display": {
    "panel": "waveshare-1.3hat"
  }
}
```

## Example: Multi-Screen Orientation

```json
{
  "socket": "/run/cyberhudd/console.sock",
  "display": {
    "panel": "waveshare-triple-screen",
    "orientation": {
      "main": "normal",
      "left-aux": "cw",
      "right-aux": "ccw"
    }
  }
}
```

## Example: Custom GPIO Pins

```json
{
  "socket": "/run/cyberhudd/console.sock",
  "i2c": "/dev/i2c-1",
  "scan": "2s",
  "display": {
    "panel": "st7789-320x240",
    "dc": "GPIO25",
    "rst": "GPIO27",
    "bl": "GPIO24",
    "disable_input": true
  }
}
```

## Example: Headless Mode

```json
{
  "display": {
    "disabled": true,
    "panel": "waveshare-1.3hat"
  }
}
```

## Example: With Persisted Policies

```json
{
  "socket": "/run/cyberhudd/console.sock",
  "i2c": "/dev/i2c-1",
  "scan": "2s",
  "policies": {
    "ticker": {"font_tier": "large", "accent": "green"},
    "attract_bokeh": {"speed": "1.5", "density": "0.8"}
  },
  "display": {
    "panel": "waveshare-1.3hat"
  }
}
```

## Example: Sliced Screen

A 240x240 screen with a large top region and two small regions below it:

```json
{
  "display": {
    "panel": "waveshare-1.3hat",
    "layout": {
      "main": [
        {"x": 0, "y": 0, "w": 240, "h": 120, "mode": "clock"},
        {"x": 0, "y": 120, "w": 120, "h": 120, "alias": "cpu", "mode": "cpu"},
        {"x": 120, "y": 120, "w": 120, "h": 120, "alias": "load"}
      ]
    }
  }
}
```

The same layout comes from `cyberhudctl display layout main 3-largetop`, then `cyberhudctl freeze layout`. Presets do not set aliases, so a frozen preset layout has none until you add them.

## See Also

- [JSON Config Examples](json-config.md) — Common configuration patterns
- [Pin Assignments](../reference/pin-assignments.md) — Board-specific default pin assignments
- [Systemd Integration](systemd.md) — Running with systemd
