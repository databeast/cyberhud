# Menu

The on-display menu: a list of the top-level screens with a selection you move with bound inputs and open with the select action.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/menu/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 menu
```

## How It Works

The menu mode renders a vertical list of selectable text entries, one per available top-level screen, with a highlight bar on the currently selected row. The list holds every display mode the region allows, except the menu itself, labelled with each mode's title and in the catalog's priority order. Every row is drawn in the same font: the largest, up to the region's normal size, in which the longest label fits the panel's width. The rows sit in the middle of the panel. When the mode activates, it always starts with the cursor on the first entry and the list scrolled to the top.

The selected row is animated by the shared [selection highlight](../configuration/highlight.md): by default its label decrypts as the selection lands on it (`highlight_select=decrypt`) and slowly pulses while it rests (`highlight_idle=pulse`). While an effect is on, the menu renders at the animation rate (33 ms) on fast panels. Set both to `none` for a still menu, which renders once a second like any mode without an animation. Slow panels always draw the selection still and keep the once-a-second rate.

While the menu is active it also lists the loaded systemd services in the background, every 2 seconds, so the [services page](#services-page) is current the moment it comes up.

The entries come from the mode catalog and the region's allowed modes, so a region restricted to a few modes shows only those. A list with nothing in it (a region that allows no mode but the menu, or a services page on a machine where systemd cannot be asked) shows a single "(no menu items)" placeholder row. The cursor position and visible scroll window are tracked internally, with automatic scroll windowing when the list exceeds the panel's visible row count.

Every supported panel resolution and capability has a menu style, and all of them draw the same list.

## Power page

The `power` sub-style (`substyle=power`) swaps the mode list for three host power actions: **Reboot**, **Halt** and **Power off**. Reach it with the Next style action, which steps from the mode list to the power page, the services page, and back.

A power action needs two presses. The first Select arms the entry, and its label asks for the second press (for example "Reboot? Select again"). Selecting it again within 5 seconds runs it. Moving the selection, changing page, or letting the 5 seconds pass disarms it. Once systemd starts the reboot, halt or power-off, every region switches to the [systemd](systemd.md) screen, which shows it.

If systemd refuses, the entry shows "Reboot failed" (or "Halt failed", "Power off failed") until the selection moves, and the daemon logs the reason. cyberhudd runs as the unprivileged `cyberhud` account, so it needs a polkit rule that lets that account reboot, halt and power off the host. The package asks during install whether to allow this, and installs the rule as `/etc/polkit-1/rules.d/50-cyberhud-power.rules` if you accept; change the answer with `sudo dpkg-reconfigure cyberhud`. Without the rule, or without polkit, the actions report that they failed.

## Services page

The `services` sub-style (`substyle=services`) lists every service systemd has loaded on the machine, running or not, sorted by name, with its state: for example `ssh: stopped` or `cyberhudweb: running` (the `.service` suffix is left off). Services systemd lists but could not load, such as masked or missing ones, are left out. The list is read every 2 seconds, so a service that starts, stops or fails on its own, or one that is loaded or unloaded, shows it. A list longer than the panel scrolls a row at a time as the selection moves.

Each service is one row showing only its state. Selecting a unit swaps the list for that unit's actions: **Stop** and **Restart** for a running unit, **Start** for any other, then **Back**. Like the power actions, each needs a confirming second press within 5 seconds: the first Select changes the row to "Stop ssh? Select again", "Restart ssh? Select again" or "Start ssh? Select again". Once the action is done, the list returns to the units with the cursor on the unit you acted on. If systemd refuses, the row shows "ssh: stop failed" (or "restart failed", "start failed") until the selection moves, and the daemon logs the reason. Back, or the Next style action, returns to the units without acting.

Starting, stopping and restarting units needs a polkit rule that lets the `cyberhud` account do it. The package asks during install whether to allow this (the default answer is no), and installs the rule as `/etc/polkit-1/rules.d/50-cyberhud-services.rules` if you accept. The rule allows start, stop and restart on any unit, since the page lists them all. Without the rule the page still shows each service's state.

## Options

--8<-- "_generated/options/menu.md"

## CLI Examples

Activate the menu mode on the main region:

```sh
cyberhudctl display set 0 menu
```

Show the power page:

```sh
cyberhudctl display menu substyle=power
```

Back to the mode list:

```sh
cyberhudctl display menu substyle=
```

Query the current menu settings:

```sh
cyberhudctl display menu
```

## Actions

The menu advertises these actions, in order. Bind them to your panel's inputs as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Select | `select` | Open the selected mode, or arm and then run the selected power or service action |
| Next item | `next_row` | Move the selection down |
| Previous item | `prev_row` | Move the selection up |
| Next style | `next_style` | Step from the mode list to the power page, the services page, and back |

On the mode list, Select opens the mode the highlighted entry names. The switch is subject to the region's allowed-mode rules, and a refused switch is logged.

When the layout has more than one region, and more than one of them may show the chosen mode, Select first asks where to show it. The list becomes the regions that allow the mode: the menu's own region, marked "(here)", and each other region with what it shows now (for example "side: Clock"), followed by Back. Choosing the menu's own region opens the mode there, as usual. Choosing another region switches that region, under its own allowed-mode rules, and the menu returns to the mode list where it was. Back, or the Next style action, returns to the mode list without switching anything. With a single region, or when no other region allows the mode, Select opens it at once. On the power and services pages, Select needs a confirming second press; see [Power page](#power-page) and [Services page](#services-page).

## Panel Compatibility

The menu needs bound inputs to move its selection. The selected row is drawn as a filled highlight bar with contrasting text, on every capability class. The menu has no icons or animated scrolling: the list moves a row at a time, the font follows the panel's width and the longest label, and the number of rows shown follows the panel's height. Slow panels draw the menu without highlight effects.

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
      <img src="../img/menu/color-fast-800x480-power_0001.png" alt="color-fast-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-800x480-services_0001.png" alt="color-fast-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x800-power_0001.png" alt="color-fast-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x800-services_0001.png" alt="color-fast-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x320-power_0001.png" alt="color-fast-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x320-services_0001.png" alt="color-fast-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x480-power_0001.png" alt="color-fast-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x480-services_0001.png" alt="color-fast-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-400x300-power_0001.png" alt="color-fast-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-400x300-services_0001.png" alt="color-fast-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-400x300_0001.png" alt="color-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-300x400-power_0001.png" alt="color-fast-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-300x400-services_0001.png" alt="color-fast-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-300x400_0001.png" alt="color-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x240-power_0001.png" alt="color-fast-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x240-services_0001.png" alt="color-fast-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x320-power_0001.png" alt="color-fast-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x320-services_0001.png" alt="color-fast-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x240-power_0001.png" alt="color-fast-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x240-services_0001.png" alt="color-fast-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-264x176-power_0001.png" alt="color-fast-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-264x176-services_0001.png" alt="color-fast-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-264x176_0001.png" alt="color-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-176x264-power_0001.png" alt="color-fast-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-176x264-services_0001.png" alt="color-fast-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-176x264_0001.png" alt="color-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-200x200-power_0001.png" alt="color-fast-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-200x200-services_0001.png" alt="color-fast-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-200x200_0001.png" alt="color-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-296x128-power_0001.png" alt="color-fast-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-296x128-services_0001.png" alt="color-fast-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-296x128_0001.png" alt="color-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x296-power_0001.png" alt="color-fast-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x296-services_0001.png" alt="color-fast-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x296_0001.png" alt="color-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x135-power_0001.png" alt="color-fast-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x135-services_0001.png" alt="color-fast-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-135x240-power_0001.png" alt="color-fast-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-135x240-services_0001.png" alt="color-fast-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-250x122-power_0001.png" alt="color-fast-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-250x122-services_0001.png" alt="color-fast-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-250x122_0001.png" alt="color-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-122x250-power_0001.png" alt="color-fast-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-122x250-services_0001.png" alt="color-fast-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-122x250_0001.png" alt="color-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-212x104-power_0001.png" alt="color-fast-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-212x104-services_0001.png" alt="color-fast-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-212x104_0001.png" alt="color-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-104x212-power_0001.png" alt="color-fast-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-104x212-services_0001.png" alt="color-fast-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-104x212_0001.png" alt="color-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x128-power_0001.png" alt="color-fast-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x128-services_0001.png" alt="color-fast-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x160-power_0001.png" alt="color-fast-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x160-services_0001.png" alt="color-fast-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x128-power_0001.png" alt="color-fast-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x128-services_0001.png" alt="color-fast-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x80-power_0001.png" alt="color-fast-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x80-services_0001.png" alt="color-fast-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-80x160-power_0001.png" alt="color-fast-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-80x160-services_0001.png" alt="color-fast-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x64-power_0001.png" alt="color-fast-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x64-services_0001.png" alt="color-fast-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x64_0001.png" alt="color-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-64x128-power_0001.png" alt="color-fast-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-64x128-services_0001.png" alt="color-fast-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-64x128_0001.png" alt="color-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x32-power_0001.png" alt="color-fast-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x32-services_0001.png" alt="color-fast-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-128x32_0001.png" alt="color-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-32x128-power_0001.png" alt="color-fast-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-32x128-services_0001.png" alt="color-fast-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-32x128_0001.png" alt="color-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-13x9-power_0001.png" alt="color-fast-13x9-power 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-13x9-services_0001.png" alt="color-fast-13x9-services 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-fast-13x9_0001.png" alt="color-fast-13x9 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/color-slow-800x480-power_0001.png" alt="color-slow-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-800x480-services_0001.png" alt="color-slow-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x800-power_0001.png" alt="color-slow-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x800-services_0001.png" alt="color-slow-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x320-power_0001.png" alt="color-slow-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x320-services_0001.png" alt="color-slow-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x480-power_0001.png" alt="color-slow-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x480-services_0001.png" alt="color-slow-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-400x300-power_0001.png" alt="color-slow-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-400x300-services_0001.png" alt="color-slow-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-300x400-power_0001.png" alt="color-slow-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-300x400-services_0001.png" alt="color-slow-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x240-power_0001.png" alt="color-slow-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x240-services_0001.png" alt="color-slow-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x320-power_0001.png" alt="color-slow-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x320-services_0001.png" alt="color-slow-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x240-power_0001.png" alt="color-slow-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x240-services_0001.png" alt="color-slow-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-264x176-power_0001.png" alt="color-slow-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-264x176-services_0001.png" alt="color-slow-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-176x264-power_0001.png" alt="color-slow-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-176x264-services_0001.png" alt="color-slow-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-200x200-power_0001.png" alt="color-slow-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-200x200-services_0001.png" alt="color-slow-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-296x128-power_0001.png" alt="color-slow-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-296x128-services_0001.png" alt="color-slow-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x296-power_0001.png" alt="color-slow-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x296-services_0001.png" alt="color-slow-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x135-power_0001.png" alt="color-slow-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x135-services_0001.png" alt="color-slow-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-135x240-power_0001.png" alt="color-slow-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-135x240-services_0001.png" alt="color-slow-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-250x122-power_0001.png" alt="color-slow-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-250x122-services_0001.png" alt="color-slow-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-122x250-power_0001.png" alt="color-slow-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-122x250-services_0001.png" alt="color-slow-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-212x104-power_0001.png" alt="color-slow-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-212x104-services_0001.png" alt="color-slow-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-104x212-power_0001.png" alt="color-slow-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-104x212-services_0001.png" alt="color-slow-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x128-power_0001.png" alt="color-slow-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x128-services_0001.png" alt="color-slow-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x160-power_0001.png" alt="color-slow-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x160-services_0001.png" alt="color-slow-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x128-power_0001.png" alt="color-slow-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x128-services_0001.png" alt="color-slow-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x80-power_0001.png" alt="color-slow-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x80-services_0001.png" alt="color-slow-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-80x160-power_0001.png" alt="color-slow-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-80x160-services_0001.png" alt="color-slow-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x64-power_0001.png" alt="color-slow-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x64-services_0001.png" alt="color-slow-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-64x128-power_0001.png" alt="color-slow-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-64x128-services_0001.png" alt="color-slow-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x32-power_0001.png" alt="color-slow-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x32-services_0001.png" alt="color-slow-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-32x128-power_0001.png" alt="color-slow-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-32x128-services_0001.png" alt="color-slow-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/grayscale-fast-800x480-power_0001.png" alt="grayscale-fast-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-800x480-services_0001.png" alt="grayscale-fast-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x800-power_0001.png" alt="grayscale-fast-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x800-services_0001.png" alt="grayscale-fast-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x320-power_0001.png" alt="grayscale-fast-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x320-services_0001.png" alt="grayscale-fast-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x480-power_0001.png" alt="grayscale-fast-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x480-services_0001.png" alt="grayscale-fast-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-400x300-power_0001.png" alt="grayscale-fast-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-400x300-services_0001.png" alt="grayscale-fast-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-400x300_0001.png" alt="grayscale-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-300x400-power_0001.png" alt="grayscale-fast-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-300x400-services_0001.png" alt="grayscale-fast-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-300x400_0001.png" alt="grayscale-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x240-power_0001.png" alt="grayscale-fast-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x240-services_0001.png" alt="grayscale-fast-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x320-power_0001.png" alt="grayscale-fast-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x320-services_0001.png" alt="grayscale-fast-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x240-power_0001.png" alt="grayscale-fast-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x240-services_0001.png" alt="grayscale-fast-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-264x176-power_0001.png" alt="grayscale-fast-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-264x176-services_0001.png" alt="grayscale-fast-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-264x176_0001.png" alt="grayscale-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-176x264-power_0001.png" alt="grayscale-fast-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-176x264-services_0001.png" alt="grayscale-fast-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-176x264_0001.png" alt="grayscale-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-200x200-power_0001.png" alt="grayscale-fast-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-200x200-services_0001.png" alt="grayscale-fast-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-200x200_0001.png" alt="grayscale-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-296x128-power_0001.png" alt="grayscale-fast-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-296x128-services_0001.png" alt="grayscale-fast-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-296x128_0001.png" alt="grayscale-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x296-power_0001.png" alt="grayscale-fast-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x296-services_0001.png" alt="grayscale-fast-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x296_0001.png" alt="grayscale-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x135-power_0001.png" alt="grayscale-fast-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x135-services_0001.png" alt="grayscale-fast-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-135x240-power_0001.png" alt="grayscale-fast-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-135x240-services_0001.png" alt="grayscale-fast-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-250x122-power_0001.png" alt="grayscale-fast-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-250x122-services_0001.png" alt="grayscale-fast-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-250x122_0001.png" alt="grayscale-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-122x250-power_0001.png" alt="grayscale-fast-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-122x250-services_0001.png" alt="grayscale-fast-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-122x250_0001.png" alt="grayscale-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-212x104-power_0001.png" alt="grayscale-fast-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-212x104-services_0001.png" alt="grayscale-fast-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-212x104_0001.png" alt="grayscale-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-104x212-power_0001.png" alt="grayscale-fast-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-104x212-services_0001.png" alt="grayscale-fast-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-104x212_0001.png" alt="grayscale-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x128-power_0001.png" alt="grayscale-fast-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x128-services_0001.png" alt="grayscale-fast-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x160-power_0001.png" alt="grayscale-fast-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x160-services_0001.png" alt="grayscale-fast-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x128-power_0001.png" alt="grayscale-fast-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x128-services_0001.png" alt="grayscale-fast-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x80-power_0001.png" alt="grayscale-fast-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x80-services_0001.png" alt="grayscale-fast-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-80x160-power_0001.png" alt="grayscale-fast-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-80x160-services_0001.png" alt="grayscale-fast-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x64-power_0001.png" alt="grayscale-fast-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x64-services_0001.png" alt="grayscale-fast-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-64x128-power_0001.png" alt="grayscale-fast-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-64x128-services_0001.png" alt="grayscale-fast-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-64x128_0001.png" alt="grayscale-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x32-power_0001.png" alt="grayscale-fast-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x32-services_0001.png" alt="grayscale-fast-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-128x32_0001.png" alt="grayscale-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-32x128-power_0001.png" alt="grayscale-fast-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-32x128-services_0001.png" alt="grayscale-fast-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-32x128_0001.png" alt="grayscale-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-16x8-power_0001.png" alt="grayscale-fast-16x8-power 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-16x8-services_0001.png" alt="grayscale-fast-16x8-services 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-16x8_0001.png" alt="grayscale-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-15x7-power_0001.png" alt="grayscale-fast-15x7-power 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-15x7-services_0001.png" alt="grayscale-fast-15x7-services 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-fast-15x7_0001.png" alt="grayscale-fast-15x7 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/grayscale-slow-800x480-power_0001.png" alt="grayscale-slow-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-800x480-services_0001.png" alt="grayscale-slow-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x800-power_0001.png" alt="grayscale-slow-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x800-services_0001.png" alt="grayscale-slow-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x320-power_0001.png" alt="grayscale-slow-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x320-services_0001.png" alt="grayscale-slow-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x480-power_0001.png" alt="grayscale-slow-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x480-services_0001.png" alt="grayscale-slow-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-400x300-power_0001.png" alt="grayscale-slow-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-400x300-services_0001.png" alt="grayscale-slow-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-300x400-power_0001.png" alt="grayscale-slow-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-300x400-services_0001.png" alt="grayscale-slow-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x240-power_0001.png" alt="grayscale-slow-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x240-services_0001.png" alt="grayscale-slow-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x320-power_0001.png" alt="grayscale-slow-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x320-services_0001.png" alt="grayscale-slow-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x240-power_0001.png" alt="grayscale-slow-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x240-services_0001.png" alt="grayscale-slow-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-264x176-power_0001.png" alt="grayscale-slow-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-264x176-services_0001.png" alt="grayscale-slow-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-176x264-power_0001.png" alt="grayscale-slow-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-176x264-services_0001.png" alt="grayscale-slow-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-200x200-power_0001.png" alt="grayscale-slow-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-200x200-services_0001.png" alt="grayscale-slow-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-296x128-power_0001.png" alt="grayscale-slow-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-296x128-services_0001.png" alt="grayscale-slow-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x296-power_0001.png" alt="grayscale-slow-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x296-services_0001.png" alt="grayscale-slow-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x135-power_0001.png" alt="grayscale-slow-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x135-services_0001.png" alt="grayscale-slow-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-135x240-power_0001.png" alt="grayscale-slow-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-135x240-services_0001.png" alt="grayscale-slow-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-250x122-power_0001.png" alt="grayscale-slow-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-250x122-services_0001.png" alt="grayscale-slow-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-122x250-power_0001.png" alt="grayscale-slow-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-122x250-services_0001.png" alt="grayscale-slow-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-212x104-power_0001.png" alt="grayscale-slow-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-212x104-services_0001.png" alt="grayscale-slow-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-104x212-power_0001.png" alt="grayscale-slow-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-104x212-services_0001.png" alt="grayscale-slow-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x128-power_0001.png" alt="grayscale-slow-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x128-services_0001.png" alt="grayscale-slow-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x160-power_0001.png" alt="grayscale-slow-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x160-services_0001.png" alt="grayscale-slow-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x128-power_0001.png" alt="grayscale-slow-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x128-services_0001.png" alt="grayscale-slow-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x80-power_0001.png" alt="grayscale-slow-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x80-services_0001.png" alt="grayscale-slow-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-80x160-power_0001.png" alt="grayscale-slow-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-80x160-services_0001.png" alt="grayscale-slow-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x64-power_0001.png" alt="grayscale-slow-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x64-services_0001.png" alt="grayscale-slow-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-64x128-power_0001.png" alt="grayscale-slow-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-64x128-services_0001.png" alt="grayscale-slow-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x32-power_0001.png" alt="grayscale-slow-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x32-services_0001.png" alt="grayscale-slow-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-32x128-power_0001.png" alt="grayscale-slow-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-32x128-services_0001.png" alt="grayscale-slow-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/mono-fast-800x480-power_0001.png" alt="mono-fast-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-800x480-services_0001.png" alt="mono-fast-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-800x480_0001.png" alt="mono-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x800-power_0001.png" alt="mono-fast-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x800-services_0001.png" alt="mono-fast-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x800_0001.png" alt="mono-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x320-power_0001.png" alt="mono-fast-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x320-services_0001.png" alt="mono-fast-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-480x320_0001.png" alt="mono-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x480-power_0001.png" alt="mono-fast-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x480-services_0001.png" alt="mono-fast-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x480_0001.png" alt="mono-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x300-power_0001.png" alt="mono-fast-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x300-services_0001.png" alt="mono-fast-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x300_0001.png" alt="mono-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-300x400-power_0001.png" alt="mono-fast-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-300x400-services_0001.png" alt="mono-fast-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-300x400_0001.png" alt="mono-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x240-power_0001.png" alt="mono-fast-400x240-power 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x240-services_0001.png" alt="mono-fast-400x240-services 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-400x240_0001.png" alt="mono-fast-400x240 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x240-power_0001.png" alt="mono-fast-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x240-services_0001.png" alt="mono-fast-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-320x240_0001.png" alt="mono-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x320-power_0001.png" alt="mono-fast-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x320-services_0001.png" alt="mono-fast-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x320_0001.png" alt="mono-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x240-power_0001.png" alt="mono-fast-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x240-services_0001.png" alt="mono-fast-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x240_0001.png" alt="mono-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-264x176-power_0001.png" alt="mono-fast-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-264x176-services_0001.png" alt="mono-fast-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-264x176_0001.png" alt="mono-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-176x264-power_0001.png" alt="mono-fast-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-176x264-services_0001.png" alt="mono-fast-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-176x264_0001.png" alt="mono-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-200x200-power_0001.png" alt="mono-fast-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-200x200-services_0001.png" alt="mono-fast-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-200x200_0001.png" alt="mono-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-296x128-power_0001.png" alt="mono-fast-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-296x128-services_0001.png" alt="mono-fast-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-296x128_0001.png" alt="mono-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x296-power_0001.png" alt="mono-fast-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x296-services_0001.png" alt="mono-fast-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x296_0001.png" alt="mono-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x135-power_0001.png" alt="mono-fast-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x135-services_0001.png" alt="mono-fast-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-240x135_0001.png" alt="mono-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-135x240-power_0001.png" alt="mono-fast-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-135x240-services_0001.png" alt="mono-fast-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-135x240_0001.png" alt="mono-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-250x122-power_0001.png" alt="mono-fast-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-250x122-services_0001.png" alt="mono-fast-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-250x122_0001.png" alt="mono-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-122x250-power_0001.png" alt="mono-fast-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-122x250-services_0001.png" alt="mono-fast-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-122x250_0001.png" alt="mono-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-168x144-power_0001.png" alt="mono-fast-168x144-power 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-168x144-services_0001.png" alt="mono-fast-168x144-services 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-168x144_0001.png" alt="mono-fast-168x144 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-212x104-power_0001.png" alt="mono-fast-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-212x104-services_0001.png" alt="mono-fast-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-212x104_0001.png" alt="mono-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-104x212-power_0001.png" alt="mono-fast-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-104x212-services_0001.png" alt="mono-fast-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-104x212_0001.png" alt="mono-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x128-power_0001.png" alt="mono-fast-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x128-services_0001.png" alt="mono-fast-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x128_0001.png" alt="mono-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x160-power_0001.png" alt="mono-fast-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x160-services_0001.png" alt="mono-fast-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x160_0001.png" alt="mono-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x128-power_0001.png" alt="mono-fast-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x128-services_0001.png" alt="mono-fast-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x80-power_0001.png" alt="mono-fast-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x80-services_0001.png" alt="mono-fast-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-160x80_0001.png" alt="mono-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-80x160-power_0001.png" alt="mono-fast-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-80x160-services_0001.png" alt="mono-fast-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-80x160_0001.png" alt="mono-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x64-power_0001.png" alt="mono-fast-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x64-services_0001.png" alt="mono-fast-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-64x128-power_0001.png" alt="mono-fast-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-64x128-services_0001.png" alt="mono-fast-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x32-power_0001.png" alt="mono-fast-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x32-services_0001.png" alt="mono-fast-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-32x128-power_0001.png" alt="mono-fast-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-32x128-services_0001.png" alt="mono-fast-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/menu/mono-slow-800x480-power_0001.png" alt="mono-slow-800x480-power 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-800x480-services_0001.png" alt="mono-slow-800x480-services 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x800-power_0001.png" alt="mono-slow-480x800-power 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x800-services_0001.png" alt="mono-slow-480x800-services 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x800_0001.png" alt="mono-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x320-power_0001.png" alt="mono-slow-480x320-power 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x320-services_0001.png" alt="mono-slow-480x320-services 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x480-power_0001.png" alt="mono-slow-320x480-power 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x480-services_0001.png" alt="mono-slow-320x480-services 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-400x300-power_0001.png" alt="mono-slow-400x300-power 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-400x300-services_0001.png" alt="mono-slow-400x300-services 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-400x300_0001.png" alt="mono-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-300x400-power_0001.png" alt="mono-slow-300x400-power 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-300x400-services_0001.png" alt="mono-slow-300x400-services 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-300x400_0001.png" alt="mono-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x240-power_0001.png" alt="mono-slow-320x240-power 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x240-services_0001.png" alt="mono-slow-320x240-services 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x320-power_0001.png" alt="mono-slow-240x320-power 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x320-services_0001.png" alt="mono-slow-240x320-services 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x240-power_0001.png" alt="mono-slow-240x240-power 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x240-services_0001.png" alt="mono-slow-240x240-services 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-264x176-power_0001.png" alt="mono-slow-264x176-power 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-264x176-services_0001.png" alt="mono-slow-264x176-services 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-264x176_0001.png" alt="mono-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-176x264-power_0001.png" alt="mono-slow-176x264-power 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-176x264-services_0001.png" alt="mono-slow-176x264-services 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-176x264_0001.png" alt="mono-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-200x200-power_0001.png" alt="mono-slow-200x200-power 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-200x200-services_0001.png" alt="mono-slow-200x200-services 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-200x200_0001.png" alt="mono-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-296x128-power_0001.png" alt="mono-slow-296x128-power 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-296x128-services_0001.png" alt="mono-slow-296x128-services 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-296x128_0001.png" alt="mono-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x296-power_0001.png" alt="mono-slow-128x296-power 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x296-services_0001.png" alt="mono-slow-128x296-services 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x296_0001.png" alt="mono-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x135-power_0001.png" alt="mono-slow-240x135-power 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x135-services_0001.png" alt="mono-slow-240x135-services 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-135x240-power_0001.png" alt="mono-slow-135x240-power 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-135x240-services_0001.png" alt="mono-slow-135x240-services 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-250x122-power_0001.png" alt="mono-slow-250x122-power 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-250x122-services_0001.png" alt="mono-slow-250x122-services 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-250x122_0001.png" alt="mono-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-122x250-power_0001.png" alt="mono-slow-122x250-power 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-122x250-services_0001.png" alt="mono-slow-122x250-services 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-122x250_0001.png" alt="mono-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-212x104-power_0001.png" alt="mono-slow-212x104-power 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-212x104-services_0001.png" alt="mono-slow-212x104-services 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-212x104_0001.png" alt="mono-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-104x212-power_0001.png" alt="mono-slow-104x212-power 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-104x212-services_0001.png" alt="mono-slow-104x212-services 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-104x212_0001.png" alt="mono-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x128-power_0001.png" alt="mono-slow-160x128-power 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x128-services_0001.png" alt="mono-slow-160x128-services 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x160-power_0001.png" alt="mono-slow-128x160-power 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x160-services_0001.png" alt="mono-slow-128x160-services 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x128-power_0001.png" alt="mono-slow-128x128-power 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x128-services_0001.png" alt="mono-slow-128x128-services 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x80-power_0001.png" alt="mono-slow-160x80-power 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x80-services_0001.png" alt="mono-slow-160x80-services 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-80x160-power_0001.png" alt="mono-slow-80x160-power 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-80x160-services_0001.png" alt="mono-slow-80x160-services 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x64-power_0001.png" alt="mono-slow-128x64-power 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x64-services_0001.png" alt="mono-slow-128x64-services 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x64_0001.png" alt="mono-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-64x128-power_0001.png" alt="mono-slow-64x128-power 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-64x128-services_0001.png" alt="mono-slow-64x128-services 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x32-power_0001.png" alt="mono-slow-128x32-power 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x32-services_0001.png" alt="mono-slow-128x32-services 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-32x128-power_0001.png" alt="mono-slow-32x128-power 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-32x128-services_0001.png" alt="mono-slow-32x128-services 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/menu/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->

















