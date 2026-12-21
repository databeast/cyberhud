# Menu

The on-display menu: a list of the top-level screens with a selection you move with bound inputs and open with the select action.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/menu/color-fast-240x240.gif" alt="color-fast-240x240 animation" width="240" height="240" style="width:min(100%,480px)">
  <figcaption>color-fast-240x240</figcaption>
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 menu
```

## How It Works

The menu mode renders a vertical list of selectable text entries — one per available top-level screen — with a cursor highlight on the currently selected row. The list items are fixed strings sourced from an internal registry of navigation destinations (STEMMA QT / QWIIC, GPIO Pins, GPIO Control, USB Bench, Serial Monitor, System), and the display is static between input events, redrawing only when the user moves the cursor. When the mode activates, it always starts with the cursor on the first entry and the list scrolled to the top.

The display redraws when an action moves the selection. There is no periodic refresh: the menu holds its rendered state until input changes it.

The data source is the hardcoded list of navigation targets built into the mode. If the items list were ever empty (which cannot occur in normal operation), the mode would display a single "(no menu items)" placeholder row. The cursor position and visible scroll window are tracked internally, with automatic scroll windowing when the list exceeds the panel's visible row count.

The `substyle` option picks the visual frame presentation. Empty (the default) picks one for each region:

- **framed** — renders the menu list inside an 8-pixel decorative tile border that covers the full panel bounds. Content is inset from the border, providing visual separation and a polished look. Requires a region at least 36 pixels wide.
- **plain** — renders the menu list with no border or decoration, maximizing the content area. Text rows fill the full panel width with zero padding. Works on panels of any size including the smallest OLEDs.

## Options

--8<-- "_generated/options/menu.md"

Configure options via the CLI:

```sh
cyberhudctl display menu substyle=<value>
```

!!! tip
    Use `substyle=framed` for a bordered menu with visual separators, or `substyle=plain` for a minimal undecorated list.

## CLI Examples

Activate the menu mode on the main region:

```sh
cyberhudctl display set 0 menu
```

Set the menu to framed:

```sh
cyberhudctl display menu substyle=framed
```

Switch to a plain undecorated layout:

```sh
cyberhudctl display menu substyle=plain
```

Query the current menu settings:

```sh
cyberhudctl display menu
```

## Actions

The menu advertises these actions, in order. Bind them to your panel's inputs as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Select | `select` | Switch the region to the selected entry's mode |
| Next item | `next_row` | Move the selection down |
| Previous item | `prev_row` | Move the selection up |
| Next style | `next_style` | Switch to the next sub-style |

Select opens the mode the highlighted entry names: STEMMA QT / QWIIC, GPIO Pins, GPIO Control, USB Bench, Serial Monitor or System. The switch is subject to the region's allowed-mode rules, and a refused switch is logged.

## Panel Compatibility

The menu needs bound inputs to move its selection. The selected row is drawn as a filled highlight bar with contrasting text, on every capability class. The menu has no icons or animated scrolling: the list moves a row at a time, and the item count and font size follow the available panel height. Slow panels redraw only when the selection moves.

The menu is the default mode of a region on a panel with input, unless the panel names another default. The first screen is the exception: it starts on the boot screen (`systemd`), which hands over to the dashboard once boot finishes. Reach the menu from there with `cyberhudctl display set <region> menu` or an input binding such as `global:switch:menu`.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Configuration](../configuration/index.md) — persistent configuration options
- [Dashboard](dashboard.md) — the screen the boot screen hands over to


<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-13x9_0001.png" alt="color-fast-13x9 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-16x8_0001.png" alt="grayscale-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-15x7_0001.png" alt="grayscale-fast-15x7 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/mono-fast-400x240_0001.png" alt="mono-fast-400x240 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-168x144_0001.png" alt="mono-fast-168x144 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->





