# Bluetooth

The devices paired with this machine, with their connection state and battery charge. Select a device with the panel's buttons to connect it, or to disconnect it when it is connected.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/bluetooth/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Quick Start

```sh
cyberhudctl display set 0 bluetooth
```

## How It Works

The mode reads the machine's first Bluetooth adapter and the devices paired with it from BlueZ, every 2 seconds, so a device that connects, disconnects or changes charge on its own shows it. It needs BlueZ (`bluetoothd`) running. The list shows only paired devices: connected ones first, then the rest, each group sorted by name.

Each row has a state lamp, an icon for the kind of device (keyboard, mouse, headphones, speaker, gamepad, phone, computer, and so on, from the kind BlueZ reports), the device's name, and at the right edge a battery bar when the device reports its charge. The lamp tells the state without relying on color:

| Lamp | Meaning |
|------|---------|
| Lit green | Connected. |
| Outline, gray | Paired, not connected. |
| Blinking amber | A connect or disconnect is running. Slow panels show it steadily lit. |
| Lit red | The last connect or disconnect failed. The row reads, for example, "Pixel 8: connect failed" until the selection moves, and the daemon logs the reason. |

On color panels the battery bar is green, turning amber at 20% charge and red at 10%, and devices not connected have gray names and icons. Grayscale panels show devices not connected in gray. 1-bit panels draw everything white, and the lamp's lit or outline shape carries the state.

While the adapter is off, the first row reads **Turn on bluetooth**; selecting it turns the adapter on. A machine without an adapter, or without BlueZ, shows "No bluetooth adapter", and one with nothing paired shows "No paired devices".

Every row is drawn in the same font: the largest, up to the region's normal size, in which the longest name fits the room the lamp, icon and battery bar leave it. Panels too short for three rows of 24-pixel icons leave the icons out, and LED matrix panels too small for text show the selected device's lamp alone. The rows sit in the middle of the panel, and a list longer than the panel scrolls a row at a time as the selection moves. Every supported panel resolution and capability has a bluetooth style, and all of them draw the same list.

## Permissions

cyberhudd runs as the unprivileged `cyberhud` account and talks to BlueZ over the system bus. The package asks during install whether the bluetooth screen may connect and disconnect devices and turn Bluetooth on (the default answer is yes), and installs a system bus policy as `/etc/dbus-1/system.d/cyberhud-bluetooth.conf` either way:

- If you accept, the policy allows the `cyberhud` account to control BlueZ.
- If you decline, the policy allows it only to read. BlueZ's own policy lets every account control it, so declining is enforced by this file. The screen still lists the paired devices and their state, and selecting one reports that it failed.

Change the answer with `sudo dpkg-reconfigure cyberhud`.

## Actions

The bluetooth mode advertises these actions, in order. Bind them to your panel's inputs as described in [Input Bindings](../configuration/input-bindings.md).

| Action | Action ID | Effect |
|--------|-----------|--------|
| Select | `select` | Connect the selected device, disconnect it when connected, or turn the adapter on |
| Next item | `next_row` | Move the selection down |
| Previous item | `prev_row` | Move the selection up |

Select acts at once, with no confirming press: selecting the row again undoes it. A row whose connect or disconnect is still running ignores the press. Connecting can take several seconds while the device answers; the lamp blinks amber until it does.

## CLI Examples

Show the bluetooth mode on the main region:

```sh
cyberhudctl display set 0 bluetooth
```

Query the current bluetooth settings:

```sh
cyberhudctl display bluetooth
```

## Panel Compatibility

The bluetooth mode needs bound inputs to move its selection and act on a device; without them it still shows the paired devices and their state. The selected row is drawn as a filled highlight bar with contrasting text, on every capability class; on 1-bit panels its lamp, icon and battery bar are drawn dark on the lit bar. The font follows the panel's width and the longest name, and the number of rows shown follows the panel's height.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Menu](menu.md) — the on-panel menu that opens this mode
- [Input Bindings](../configuration/input-bindings.md) — binding panel buttons to actions
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands


<!-- snapshot-gallery:start -->
## Snapshots

=== "Color Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/color-fast-800x480_0001.png" alt="color-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-480x800_0001.png" alt="color-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-480x320_0001.png" alt="color-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-320x480_0001.png" alt="color-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-400x300_0001.png" alt="color-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-300x400_0001.png" alt="color-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-320x240_0001.png" alt="color-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-240x320_0001.png" alt="color-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-240x240_0001.png" alt="color-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-264x176_0001.png" alt="color-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-176x264_0001.png" alt="color-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-200x200_0001.png" alt="color-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-296x128_0001.png" alt="color-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-128x296_0001.png" alt="color-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-240x135_0001.png" alt="color-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-135x240_0001.png" alt="color-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-250x122_0001.png" alt="color-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-122x250_0001.png" alt="color-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-212x104_0001.png" alt="color-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-104x212_0001.png" alt="color-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-160x128_0001.png" alt="color-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-128x160_0001.png" alt="color-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-128x128_0001.png" alt="color-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-160x80_0001.png" alt="color-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-80x160_0001.png" alt="color-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-128x64_0001.png" alt="color-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-64x128_0001.png" alt="color-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-128x32_0001.png" alt="color-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-32x128_0001.png" alt="color-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-fast-13x9_0001.png" alt="color-fast-13x9 13x9" loading="lazy">
      <figcaption>13x9</figcaption>
    </figure>
    </div>

=== "Color Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/color-slow-800x480_0001.png" alt="color-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-480x800_0001.png" alt="color-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-480x320_0001.png" alt="color-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-320x480_0001.png" alt="color-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-400x300_0001.png" alt="color-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-300x400_0001.png" alt="color-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-320x240_0001.png" alt="color-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-240x320_0001.png" alt="color-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-240x240_0001.png" alt="color-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-264x176_0001.png" alt="color-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-176x264_0001.png" alt="color-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-200x200_0001.png" alt="color-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-296x128_0001.png" alt="color-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-128x296_0001.png" alt="color-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-240x135_0001.png" alt="color-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-135x240_0001.png" alt="color-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-250x122_0001.png" alt="color-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-122x250_0001.png" alt="color-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-212x104_0001.png" alt="color-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-104x212_0001.png" alt="color-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-160x128_0001.png" alt="color-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-128x160_0001.png" alt="color-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-128x128_0001.png" alt="color-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-160x80_0001.png" alt="color-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-80x160_0001.png" alt="color-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-128x64_0001.png" alt="color-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-64x128_0001.png" alt="color-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-128x32_0001.png" alt="color-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/color-slow-32x128_0001.png" alt="color-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Grayscale Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/grayscale-fast-800x480_0001.png" alt="grayscale-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-480x800_0001.png" alt="grayscale-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-480x320_0001.png" alt="grayscale-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-320x480_0001.png" alt="grayscale-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-400x300_0001.png" alt="grayscale-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-300x400_0001.png" alt="grayscale-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-320x240_0001.png" alt="grayscale-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-240x320_0001.png" alt="grayscale-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-240x240_0001.png" alt="grayscale-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-264x176_0001.png" alt="grayscale-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-176x264_0001.png" alt="grayscale-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-200x200_0001.png" alt="grayscale-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-296x128_0001.png" alt="grayscale-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-128x296_0001.png" alt="grayscale-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-240x135_0001.png" alt="grayscale-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-135x240_0001.png" alt="grayscale-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-250x122_0001.png" alt="grayscale-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-122x250_0001.png" alt="grayscale-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-212x104_0001.png" alt="grayscale-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-104x212_0001.png" alt="grayscale-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-160x128_0001.png" alt="grayscale-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-128x160_0001.png" alt="grayscale-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-128x128_0001.png" alt="grayscale-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-160x80_0001.png" alt="grayscale-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-80x160_0001.png" alt="grayscale-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-128x64_0001.png" alt="grayscale-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-64x128_0001.png" alt="grayscale-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-128x32_0001.png" alt="grayscale-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-32x128_0001.png" alt="grayscale-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-16x8_0001.png" alt="grayscale-fast-16x8 16x8" loading="lazy">
      <figcaption>16x8</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-fast-15x7_0001.png" alt="grayscale-fast-15x7 15x7" loading="lazy">
      <figcaption>15x7</figcaption>
    </figure>
    </div>

=== "Grayscale Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/grayscale-slow-800x480_0001.png" alt="grayscale-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-480x800_0001.png" alt="grayscale-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-480x320_0001.png" alt="grayscale-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-320x480_0001.png" alt="grayscale-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-400x300_0001.png" alt="grayscale-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-300x400_0001.png" alt="grayscale-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-320x240_0001.png" alt="grayscale-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-240x320_0001.png" alt="grayscale-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-240x240_0001.png" alt="grayscale-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-264x176_0001.png" alt="grayscale-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-176x264_0001.png" alt="grayscale-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-200x200_0001.png" alt="grayscale-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-296x128_0001.png" alt="grayscale-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-128x296_0001.png" alt="grayscale-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-240x135_0001.png" alt="grayscale-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-135x240_0001.png" alt="grayscale-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-250x122_0001.png" alt="grayscale-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-122x250_0001.png" alt="grayscale-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-212x104_0001.png" alt="grayscale-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-104x212_0001.png" alt="grayscale-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-160x128_0001.png" alt="grayscale-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-128x160_0001.png" alt="grayscale-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-128x128_0001.png" alt="grayscale-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-160x80_0001.png" alt="grayscale-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-80x160_0001.png" alt="grayscale-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-128x64_0001.png" alt="grayscale-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-64x128_0001.png" alt="grayscale-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-128x32_0001.png" alt="grayscale-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/grayscale-slow-32x128_0001.png" alt="grayscale-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Fast"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/mono-fast-800x480_0001.png" alt="mono-fast-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-480x800_0001.png" alt="mono-fast-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-480x320_0001.png" alt="mono-fast-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-320x480_0001.png" alt="mono-fast-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-400x300_0001.png" alt="mono-fast-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-300x400_0001.png" alt="mono-fast-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-400x240_0001.png" alt="mono-fast-400x240 400x240" loading="lazy">
      <figcaption>400x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-320x240_0001.png" alt="mono-fast-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-240x320_0001.png" alt="mono-fast-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-240x240_0001.png" alt="mono-fast-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-264x176_0001.png" alt="mono-fast-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-176x264_0001.png" alt="mono-fast-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-200x200_0001.png" alt="mono-fast-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-296x128_0001.png" alt="mono-fast-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-128x296_0001.png" alt="mono-fast-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-240x135_0001.png" alt="mono-fast-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-135x240_0001.png" alt="mono-fast-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-250x122_0001.png" alt="mono-fast-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-122x250_0001.png" alt="mono-fast-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-168x144_0001.png" alt="mono-fast-168x144 168x144" loading="lazy">
      <figcaption>168x144</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-212x104_0001.png" alt="mono-fast-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-104x212_0001.png" alt="mono-fast-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-160x128_0001.png" alt="mono-fast-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-128x160_0001.png" alt="mono-fast-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-128x128_0001.png" alt="mono-fast-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-160x80_0001.png" alt="mono-fast-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-80x160_0001.png" alt="mono-fast-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-128x64_0001.png" alt="mono-fast-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-64x128_0001.png" alt="mono-fast-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-128x32_0001.png" alt="mono-fast-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-fast-32x128_0001.png" alt="mono-fast-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

=== "Mono Slow"

    <div class="snapshot-grid">
    <figure>
      <img src="../img/bluetooth/mono-slow-800x480_0001.png" alt="mono-slow-800x480 800x480" loading="lazy">
      <figcaption>800x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-480x800_0001.png" alt="mono-slow-480x800 480x800" loading="lazy">
      <figcaption>480x800</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-480x320_0001.png" alt="mono-slow-480x320 480x320" loading="lazy">
      <figcaption>480x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-320x480_0001.png" alt="mono-slow-320x480 320x480" loading="lazy">
      <figcaption>320x480</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-400x300_0001.png" alt="mono-slow-400x300 400x300" loading="lazy">
      <figcaption>400x300</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-300x400_0001.png" alt="mono-slow-300x400 300x400" loading="lazy">
      <figcaption>300x400</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-320x240_0001.png" alt="mono-slow-320x240 320x240" loading="lazy">
      <figcaption>320x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-240x320_0001.png" alt="mono-slow-240x320 240x320" loading="lazy">
      <figcaption>240x320</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-240x240_0001.png" alt="mono-slow-240x240 240x240" loading="lazy">
      <figcaption>240x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-264x176_0001.png" alt="mono-slow-264x176 264x176" loading="lazy">
      <figcaption>264x176</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-176x264_0001.png" alt="mono-slow-176x264 176x264" loading="lazy">
      <figcaption>176x264</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-200x200_0001.png" alt="mono-slow-200x200 200x200" loading="lazy">
      <figcaption>200x200</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-296x128_0001.png" alt="mono-slow-296x128 296x128" loading="lazy">
      <figcaption>296x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-128x296_0001.png" alt="mono-slow-128x296 128x296" loading="lazy">
      <figcaption>128x296</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-240x135_0001.png" alt="mono-slow-240x135 240x135" loading="lazy">
      <figcaption>240x135</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-135x240_0001.png" alt="mono-slow-135x240 135x240" loading="lazy">
      <figcaption>135x240</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-250x122_0001.png" alt="mono-slow-250x122 250x122" loading="lazy">
      <figcaption>250x122</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-122x250_0001.png" alt="mono-slow-122x250 122x250" loading="lazy">
      <figcaption>122x250</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-212x104_0001.png" alt="mono-slow-212x104 212x104" loading="lazy">
      <figcaption>212x104</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-104x212_0001.png" alt="mono-slow-104x212 104x212" loading="lazy">
      <figcaption>104x212</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-160x128_0001.png" alt="mono-slow-160x128 160x128" loading="lazy">
      <figcaption>160x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-128x160_0001.png" alt="mono-slow-128x160 128x160" loading="lazy">
      <figcaption>128x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-128x128_0001.png" alt="mono-slow-128x128 128x128" loading="lazy">
      <figcaption>128x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-160x80_0001.png" alt="mono-slow-160x80 160x80" loading="lazy">
      <figcaption>160x80</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-80x160_0001.png" alt="mono-slow-80x160 80x160" loading="lazy">
      <figcaption>80x160</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-128x64_0001.png" alt="mono-slow-128x64 128x64" loading="lazy">
      <figcaption>128x64</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-64x128_0001.png" alt="mono-slow-64x128 64x128" loading="lazy">
      <figcaption>64x128</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-128x32_0001.png" alt="mono-slow-128x32 128x32" loading="lazy">
      <figcaption>128x32</figcaption>
    </figure>
    <figure>
      <img src="../img/bluetooth/mono-slow-32x128_0001.png" alt="mono-slow-32x128 32x128" loading="lazy">
      <figcaption>32x128</figcaption>
    </figure>
    </div>

<!-- snapshot-gallery:end -->


