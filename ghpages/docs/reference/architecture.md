# Architecture

cyberhud is split into a small set of boundaries: binaries, control plane, render plane, and hardware. Modes are one pluggable part of a larger render pipeline.

## Component Map

Each box is a Go package directory and every arrow is an import: `A --> B` means code in A imports code in B. A test (`buildtools/doccheck`) checks this map against `go list`, so it cannot drift from the code.

```mermaid
graph TB
    subgraph Binaries
        CTL[cmd/cyberhudctl]
        WEB[cmd/cyberhudweb]
        MAIN[cmd/cyberhudd]
        DAEMON[internal/cyberhudd]
    end

    subgraph Control Plane
        CONSOLE[runtime/console]
        PROTO[internal/consoleproto]
        PORTS[runtime<br/>ports]
        HOST[runtime/host]
        CATALOG[display/catalog]
    end

    subgraph Render Plane
        UI[runtime/ui]
        REGION[display/region]
        MODEAPI[display/modeapi]
        MODES[displaymodes]
        MODEKIT[display/modekit]
        FEEDKIT[display/feedkit]
        ATTRACTKIT[display/attractkit]
        STYLE[display/style]
        WIDGETS[display/widgets]
        SURFACE[display/surface]
    end

    subgraph Hardware
        PANELS[hardware/panels]
        DRIVER[hardware/driver]
        PANELCAP[hardware/panelcap]
        GPIO[hardware/gpio]
        INPUT[hardware/input]
    end

    MAIN --> DAEMON
    CTL --> PANELS
    CTL --> PROTO
    WEB --> PROTO

    DAEMON --> CATALOG
    DAEMON --> CONSOLE
    DAEMON --> DRIVER
    DAEMON --> GPIO
    DAEMON --> INPUT
    DAEMON --> MODEAPI
    DAEMON --> MODES
    DAEMON --> PANELS
    DAEMON --> PORTS
    DAEMON --> REGION
    DAEMON --> SURFACE
    DAEMON --> UI

    CONSOLE --> CATALOG
    CONSOLE --> DRIVER
    CONSOLE --> GPIO
    CONSOLE --> INPUT
    CONSOLE --> MODEAPI
    CONSOLE --> PORTS
    CONSOLE --> PROTO
    CONSOLE --> REGION
    CONSOLE --> SURFACE
    PORTS --> CATALOG
    PORTS --> INPUT
    PORTS --> MODEAPI

    UI --> CATALOG
    UI --> INPUT
    UI --> MODEAPI
    UI --> PANELCAP
    UI --> PORTS
    UI --> REGION
    UI --> STYLE
    UI --> SURFACE
    UI --> WIDGETS

    REGION --> CATALOG
    REGION --> DRIVER
    REGION --> INPUT
    REGION --> MODEAPI
    REGION --> PANELCAP
    REGION --> SURFACE
    MODEAPI --> STYLE
    MODEAPI --> SURFACE

    MODES --> ATTRACTKIT
    MODES --> CATALOG
    MODES --> FEEDKIT
    MODES --> GPIO
    MODES --> HOST
    MODES --> MODEAPI
    MODES --> MODEKIT
    MODES --> PANELCAP
    MODES --> PORTS
    MODES --> STYLE
    MODES --> SURFACE
    MODES --> WIDGETS

    ATTRACTKIT --> CATALOG
    ATTRACTKIT --> MODEAPI
    ATTRACTKIT --> MODEKIT
    ATTRACTKIT --> PANELCAP
    ATTRACTKIT --> STYLE
    ATTRACTKIT --> SURFACE
    ATTRACTKIT --> WIDGETS
    FEEDKIT --> MODEKIT
    FEEDKIT --> STYLE
    FEEDKIT --> SURFACE
    MODEKIT --> STYLE
    MODEKIT --> SURFACE

    CATALOG --> SURFACE
    STYLE --> PANELCAP
    STYLE --> SURFACE
    STYLE --> WIDGETS
    WIDGETS --> STYLE
    WIDGETS --> SURFACE
    SURFACE --> PANELCAP

    PANELS --> DRIVER
    PANELS --> INPUT
    PANELS --> PANELCAP
    PANELS --> STYLE
    PANELS --> SURFACE
    DRIVER --> PANELCAP
    DRIVER --> SURFACE
```

Some of these arrows are scheduled to go: `PANELS --> STYLE`, `PANELS --> SURFACE` and `DRIVER --> SURFACE` (hardware depending on display).

## Binaries

`cmd/cyberhudd` is the daemon. It resolves the selected panel, plans each screen's modes, starts the display, and once the display is bound starts the console server with it.

`cmd/cyberhudctl` is the client. It speaks the same line-oriented socket protocol as any other tool that can connect to the daemon’s Unix socket.

## Control Plane

`runtime/console` exposes the command protocol. It serves status queries, GPIO inspection, display switching, policy operations, and mode-specific commands over a Unix domain socket. It reads and controls the display through its own `Display` and `Orienter` interfaces, which the daemon's region manager and flush path satisfy.

`display/catalog` stores built-in mode metadata and command definitions. The region manager holds the live mode state. That means `cyberhudctl display modes` and `cyberhudctl display set ...` are looking at shared runtime state, not at a hardcoded list of display packages.

## Render Plane

The render path is built around `display/region`:

1. `ActivatePanel` builds a `VirtualDisplay`.
2. `RegionManager` carves non-overlapping regions out of that framebuffer.
3. `FlushPath` pushes each physical screen’s rectangle to hardware.
4. `RenderLoop` drives per-region rendering and input dispatch.
5. `RegionManager.Switch` queues runtime mode changes, and the render loop applies them between frames.

`runtime/ui` provides the `RegionRenderer` implementation that bridges an active mode instance to the drawing surface. It asks the mode for `ViewData`, resolves fonts and layout, and renders the result onto the region’s surface.

`displaymodes` contains the mode instances themselves. A mode package registers its metadata with `display/catalog`, exposes a `ModeInstance`, and may provide its own commands or tick behavior.

## Hardware

`hardware/panels` describes board-level panel products, screen geometry, controller choice, and input mappings. Those definitions are turned into physical screen positions for the render pipeline.

`hardware/driver` owns the chipset-level draw targets and lower-level display helpers. `hardware/input` and `hardware/gpio` provide the event and pin-state plumbing used by the daemon and control commands.

## Startup Flow

```mermaid
flowchart TD
    A[Parse flags + config] --> B[Resolve panel definition]
    B --> C[Open hardware drivers]
    C --> D[Build panel activation state]
    D --> E[Activate regions]
    E --> F[Start console socket]
    E --> G[Start render loop]
    G --> H[Render active modes]
    F --> I[Accept cyberhudctl commands]
```

## Mode Lifecycle

Display modes are self-contained packages under `displaymodes/`. In practice they:

1. Register built-in metadata in `display/catalog`.
2. Implement the mode instance used by the renderer.
3. Optionally register mode-specific console commands.
4. Optionally provide tick-rate or panel-hint helpers when the mode needs them.

The mode packages are plug-ins; the architecture is the pipeline they plug into. See [Display Modes](../display-modes/index.md) for the mode catalog itself.
