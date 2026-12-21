# Pimoroni HyperPixel 4.0

The Pimoroni HyperPixel 4.0 is a 4.0-inch 480×800 IPS display that connects to the Raspberry Pi's DPI parallel RGB interface. The kernel drives it as a regular DRM display, and CyberHUD draws on it through a Wayland compositor rather than over SPI or I2C.

One panel definition covers both the plain and the touch version of the board. Touch input is not supported yet, so the touch version works as a display only.

!!! warning "Not yet tested on hardware"
    The Wayland output for this panel is new and has not been run on a real HyperPixel yet.

`cyberhudd` starts the [cage](https://github.com/cage-kiosk/cage) kiosk compositor on the display itself and draws on it as cage's only window. cage takes over the whole display, so the HyperPixel must not also be running a desktop session.

## Quick Start

The board needs two things besides `cyberhudd`: its device-tree overlay enabled in the boot configuration, and cage installed.

### With the cyberhud package

Install the `.deb` from [GitHub Releases](https://github.com/databeast/cyberhud/releases) and choose `pimoroni-hyperpixel-4.0` when asked for the display panel. The package then:

- offers to add `dtoverlay=vc4-kms-dpi-hyperpixel4` to `config.txt`, saving the previous file as a timestamped backup next to it, and reports what it changed
- installs cage along with it, as a recommended package

Reboot once the overlay is added. To choose a different panel, or to be asked about the overlay again, run `sudo dpkg-reconfigure cyberhud`.

### By hand

Add this line to `/boot/firmware/config.txt` (`/boot/config.txt` on older releases) and reboot:

```ini
dtoverlay=vc4-kms-dpi-hyperpixel4
```

Install cage:

```sh
sudo apt install cage
```

Then select the panel:

=== "CLI"

    ```sh
    sudo ./cyberhudd -panel pimoroni-hyperpixel-4.0
    ```

=== "JSON config"

    In your `/etc/cyberhudd.json`:

    ```json
    {
      "display": {
        "panel": "pimoroni-hyperpixel-4.0"
      }
    }
    ```

## Display Characteristics

| Property | Value |
|----------|-------|
| Resolution | 480 × 800 pixels (portrait) |
| Size | 4.0" diagonal, about 233 PPI |
| Color format | 18-bit RGB666 over DPI |
| Controller | cage Wayland compositor on the DPI DRM output, started by `cyberhudd` |
| Interface | DPI (40-pin header) |
| Input | None (touch not yet supported) |

## Pin Usage

DPI uses most of the 40-pin header for the parallel pixel bus, so the HyperPixel leaves little room for other hardware. CyberHUD does not drive any of these pins itself; the overlay hands them to the display.

The board is large enough to split into several regions. See [Regions](regions.md) and `cyberhudctl display layout`.

## Troubleshooting

CyberHUD emits detailed diagnostic logs during panel initialization. Check them with:

```sh
sudo journalctl -u cyberhudd.service -n 50
```

### Common Issues

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| `wayland: cage is not installed` | cage is missing; the package only recommends it, so it is skipped when recommended packages are not installed | `sudo apt install cage` |
| `cage exited before it was ready` with a session or seat message | cage cannot take control of the display: another compositor holds it, or cyberhudd has no seat access | Free the display, and give `cyberhudd` seat access |
| Screen stays dark after boot | The overlay is not enabled | Run `sudo dpkg-reconfigure cyberhud` and accept the boot configuration change, or add `dtoverlay=vc4-kms-dpi-hyperpixel4` to `config.txt` yourself, then reboot |
| Other HATs or I2C sensors stop working | DPI claims most of the GPIO header | Move other hardware off the pins the overlay uses, or use a different display |

## Related Pages

- [Hardware Identification](hardware.md) — find your panel name
- [Regions](regions.md) — split the screen into several regions
- [JSON Config Examples](../configuration/json-config.md) — full configuration file setup
