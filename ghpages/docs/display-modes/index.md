# Display Modes

Display modes control what content is rendered on your attached panel. Each mode is a self-contained module that produces a view — text rows and sprites — which the region renderer draws to the display surface. CyberHUD ships with display modes covering everything from clocks and system dashboards to serial monitors, interactive menus, and user-driven gauges.

## Mode Summary

| Mode ID | Title | Summary |
|---------|-------|---------|
| [attract_biohazard](attract_biohazard.md) | Biohazard | A containment-lab monitor: heartbeat trace, creeping gauges, an alarm, then a flatline |
| [attract_biometric](attract_biometric.md) | Biometric | A retinal scan that fails once with NO MATCH, then confirms the identity |
| [attract_bokeh](attract_bokeh.md) | Bokeh | Soft out-of-focus light circles drifting with gentle color variation |
| [attract_cube](attract_cube.md) | Cube | A translucent cube tumbling in 3D |
| [attract_dronehud](attract_dronehud.md) | Drone HUD | A night-vision drone view with a compass ribbon, ladders and a reticle locking onto a target |
| [attract_fireplace](attract_fireplace.md) | Fireplace | A roaring fire that builds, burns and dies back, with curling flames and a white-hot core |
| [attract_flythrough](attract_flythrough.md) | Fly-Through | A flight down a wireframe tunnel through firewall gates to a burst of light at the core |
| [attract_frontpanel](attract_frontpanel.md) | Front Panel | A mainframe operator console of counting LEDs and flipping switches that ends in HALT |
| [attract_geometric](attract_geometric.md) | Geometric | Rotating semi-transparent rectangles with sinusoidal fades and drifting pseudocode fragments |
| [attract_hexcrack](attract_hexcrack.md) | Hex Crack | A wall of churning hex with a password brute-forced out of it, ending in ACCESS GRANTED |
| [attract_icebreaker](attract_icebreaker.md) | ICE Breaker | A breaker program cracking layer after layer of hostile ICE until the core falls |
| [attract_imin](attract_imin.md) | I'm In | A wall of editor windows all typing at once, then one line left on screen |
| [attract_lake](attract_lake.md) | Lake Rain | Raindrops ripple a still lake, bending the neon sign reflections lying on its surface |
| [attract_matrix](attract_matrix.md) | Matrix | Animated matrix digital rain effect with scrolling columns of pseudorandom glyphs |
| [attract_neonstreet](attract_neonstreet.md) | Neon Street | Stuttering neon signs over a rain-slicked street, with reflections, ripples and a lone figure |
| [attract_netmap](attract_netmap.md) | Net Map | A network of nodes with a route traced hop by hop and the target going critical |
| [attract_particles](attract_particles.md) | Particles | Drifting firefly-like particles with color cycling and edge-wrapping motion |
| [attract_plasma](attract_plasma.md) | Plasma | Lava-lamp plasma blob effect with smooth morphing color gradients and configurable spatial frequency |
| [attract_popsquares](attract_popsquares.md) | Pop Squares | A calm grid of color cells that gently pulse and fade — a supercomputer idling |
| [attract_popups](attract_popups.md) | Pop-ups | Alarm windows piling up faster than anyone could read them, then one giant ACCESS GRANTED |
| [attract_punchtape](attract_punchtape.md) | Punch Tape | A paper tape feeding past a lit read head while the message it encodes types out |
| [attract_reels](attract_reels.md) | Tape Deck | A tape deck with turning reels, a counter and a dancing level meter |
| [attract_shapes](attract_shapes.md) | Shapes | Pulsing and rotating geometric shapes with configurable complexity and speed |
| [attract_skyline](attract_skyline.md) | Skyline | A neon city against a synthwave horizon, with a link resolving overhead |
| [attract_slogans](attract_slogans.md) | Slogans | Retro-futurist slogans over a synthwave horizon, with CRT, glitch and neon effects |
| [attract_starfield](attract_starfield.md) | Starfield | Perspective depth starfield effect with stars emanating from a central vanishing point |
| [attract_terminal](attract_terminal.md) | Terminal | A green phosphor shell typing out an intrusion, line by line |
| [attract_waveform](attract_waveform.md) | Waveform | Oscilloscope-style animated waveform traces with phosphor persistence |
| [bluetooth](bluetooth.md) | Bluetooth | Paired Bluetooth devices with their connection state and battery; select connects or disconnects one |
| [clock](clock.md) | Clock | Current time, date, and weekday sized for secondary displays |
| [cpu](cpu.md) | CPU | Live per-core CPU load as a wall of bars |
| [cycle](cycle.md) | Cycle | Auto-cycles through configured display modes on one or more regions at a configurable interval |
| [dashboard](dashboard.md) | Dashboard | Glanceable liveness panel showing hostname, uptime heartbeat, IP, WiFi, version, and overall health |
| [gauges](gauges.md) | Gauges | Values your own scripts push, drawn as bars, dials, rings, lamps, readouts or sparklines |
| [gpio](gpio.md) | GPIO | What the GPIO header is doing: driven and read pins with their levels, and which buses are up |
| [gpio_control](gpio_control.md) | GPIO Control | Interactive mode for toggling GPIO pins. Navigate with up/down, toggle with primary button |
| [image](image.md) | Image | Externally supplied image displayed full-panel with configurable scaling policy |
| [launch](launch.md) | Launch | Runs a command while active and shows its stdout and stderr |
| [load](load.md) | Load | Processes straining the system right now, and why |
| [menu](menu.md) | Menu | Main menu listing the top-level screens; the select action opens an entry |
| [mqtt](mqtt.md) | MQTT | Live MQTT message stream with JSON field filtering |
| [schedule](schedule.md) | Schedule | Shows the calendar event active right now from a local or remote iCalendar (.ics) source |
| [pager](pager.md) | Pager | Tails a file, pipe, or socket with scrolling, typing, or page transitions |
| [power](power.md) | Power | Supply health: undervoltage and throttling, battery voltage trend, and USB power faults |
| [qrcode](qrcode.md) | QR Code | Labelled QR codes for WiFi, links, contacts and this device, cycled in turn |
| [serial](serial.md) | Serial Monitor | Live serial console monitor with auto-select and configurable port/baud |
| [servicemon](servicemon.md) | Service Monitor | Which TCP and UDP ports you listed are bound on a network interface, and the process holding each |
| [stemma](stemma.md) | STEMMA | Detected STEMMA QT / QWIIC device list or compact device summary |
| [system](system.md) | System | Host, uptime, and IP address information |
| [systemd](systemd.md) | Systemd Boot | Boot progress and target transition diagnostics |
| [thermal](thermal.md) | Thermal | Dedicated thermal monitoring with per-zone temperatures, history graphs, and threshold alerts |
| [ticker](ticker.md) | Ticker | Multi-style externally supplied text stream with color TFT, mono OLED, grayscale, and slow-refresh panel support |
| [usb](usb.md) | USB Bench | Highlights the most recently connected USB device for bench identification |
| [users](users.md) | Users | Who is logged in, with where from, idle time and session length |
| [wifi](wifi.md) | WiFi | Real-time wireless network status with signal bars, quality bar, and connection details |
| [zmq](zmq.md) | ZMQ | Live ZeroMQ message stream with JSON field filtering |

## Listing Available Modes

A panel definition can exclude modes that make no sense on it. To see which modes are enabled for your active panel:

```sh
cyberhudctl display modes
```

For detailed mode metadata including configuration options:

```sh
cyberhudctl help modes
```

!!! tip
    The output of `cyberhudctl display modes` lists the modes the region can switch to: every registered mode except those its panel definition excludes.

## Switching Modes

Switch the active display mode using either syntax:

```sh
# Switch to clock mode on the main region
cyberhudctl display set 0 clock
```

You can also cycle through modes:

```sh
cyberhudctl display next main.0
cyberhudctl display prev main.0
```

Regions are addressed using `<surface>.<index>` notation (e.g., `main.0`, `left-aux.0`) or bare integer coordinator indices (`0`, `1`, `2`). Run `cyberhudctl display regions` to see configured regions.

!!! note
    If you are new to `cyberhudctl`, see the [Getting Started CLI page](../getting-started/cli.md) for an introduction to command syntax and connection setup.

## Mode Availability

```mermaid
flowchart TD
    PANEL[Panel Definition] --> HAS_INPUT{Has input pins?}
    HAS_INPUT -->|Yes| INTERACTIVE[Interactive mode set<br/>menu, gpio-control, ...]
    HAS_INPUT -->|No| PASSIVE[Passive mode set<br/>dashboard, clock, ...]
    INTERACTIVE --> RESOLUTION{Resolution / color depth}
    PASSIVE --> RESOLUTION
    RESOLUTION --> AVAILABLE[Available modes for panel]
```

Not all modes are available on every panel. The available modes depend on:

- **Input controls** — Modes advertise actions, and you bind your panel's inputs to them (see [Input Bindings](../configuration/input-bindings.md)). Interactive modes like `menu` and `gpio-control` need bound inputs. Panels without input run in passive mode with `dashboard` as the default.
- **Display capabilities** — Some modes produce content optimized for specific resolutions or color depths.
- **Panel configuration** — Every registered mode is available on a screen unless its panel definition excludes it.

Use `cyberhudctl display modes` to see which modes are enabled for your active panel.

## How Modes Work

```mermaid
flowchart LR
    subgraph "Mode Package (e.g. clock)"
        IMPL[Implements ModeInstance interface]
        REG[Register in registry via init]
        CAT[Publish catalog metadata]
        CMD[Register console commands]
    end

    subgraph "Runtime"
        TICK[Render tick] --> BV[Call BuildView]
        BV --> COMP[Composite onto surface]
        COMP --> FLUSH[Flush to display hardware]
    end

    IMPL --> BV
    REG --> TICK
    CAT --> CLI[cyberhudctl discovery]
```

Each display mode is a Go package under `displaymodes/` that:

1. **Implements the `ModeInstance` interface** — provides `BuildView()` and lifecycle methods
2. **Registers in the central mode registry** at import time via an `init()` function
3. **Publishes catalog metadata** (title, summary, options) for CLI discoverability
4. **Optionally registers console commands** for mode-specific interaction (e.g. `ticker set`, `image set`)

The daemon's UI loop queries the active mode on each render tick, calls `BuildView()` to get the current view (text rows with their colors, and sprites), and composites the result onto the display surface.

For more on how this fits into the overall system, see the [Architecture](../reference/architecture.md) page.
