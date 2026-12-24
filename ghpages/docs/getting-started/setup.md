# Setup

This guide walks you through setting up cyberhud for the first time, from identifying your display to running the daemon and controlling it via CLI.

**Time estimate:** 10–15 minutes

## Step 1: Identify Your Display

Before starting, determine which display panel matches your hardware. See the [Hardware Identification](hardware.md) page for a full list of supported displays and detection commands.

## Step 2: Enable SPI on Your Raspberry Pi

CyberHUD communicates with displays over SPI. Enable it using `raspi-config`:

```sh
sudo raspi-config
```

Navigate to **Interface Options** and enable:

- **SPI** (required for all displays)
- **I2C** (optional — only needed for STEMMA QT / QWIIC accessory sensors, and for a battery gauge such as an ADS1115, INA219 or MAX17048 read by the [Power](../display-modes/power.md) mode)

Reboot after making changes:

```sh
sudo reboot
```

## Step 3: Install

### From a Release Package (recommended)

Prebuilt Debian packages for `arm64` (Raspberry Pi) and `amd64` are published on the
[GitHub Releases page](https://github.com/databeast/cyberhud/releases). Check which one
your system needs:

```sh
dpkg --print-architecture
```

Download the matching `cyberhud_<version>-1_<arch>.deb` from the latest release and install it:

```sh
sudo apt install ./cyberhud_<version>-1_arm64.deb
```

The package installs `cyberhudd`, `cyberhudctl`, and `cyberhudweb` to `/usr/bin` and
enables the `cyberhudd` service. During install it asks:

- which display panel is attached (written to `/etc/cyberhudd.json`)
- which local users may use `cyberhudctl` (added to the `cyberhud` group; takes effect at their next login)
- whether the [menu](../display-modes/menu.md)'s power page may reboot, halt and power off the machine
  (installs a polkit rule as `/etc/polkit-1/rules.d/50-cyberhud-power.rules`)
- whether the menu's services page may start, stop and restart systemd units
  (installs a polkit rule as `/etc/polkit-1/rules.d/50-cyberhud-services.rules`; off unless you accept)
- whether the [service monitor](../display-modes/servicemon.md) may name the process holding each port
  (grants the daemon `CAP_SYS_PTRACE` through a systemd drop-in,
  `/etc/systemd/system/cyberhudd.service.d/50-cyberhud-ptrace.conf`; off unless you accept)
- whether the [bluetooth](../display-modes/bluetooth.md) screen may connect and disconnect paired
  devices and turn Bluetooth on (installs a system bus policy as
  `/etc/dbus-1/system.d/cyberhud-bluetooth.conf` that allows it, or one that allows only reading)
- whether to start the `cyberhudweb` web UI automatically, and which `host:port` it listens on
  (written to `/etc/default/cyberhudweb`). Use `0.0.0.0:8080` on a headless machine so you
  can reach it from another computer. The web UI has no authentication.

Change any of these later with `sudo dpkg-reconfigure cyberhud`. See
[Systemd Integration](../configuration/systemd.md).

### From Source

Building from source needs a Go toolchain:

```sh
cd /path/to/cyberhud
make generate
go build -o cyberhudd ./cmd/cyberhudd
go build -o cyberhudctl ./cmd/cyberhudctl
```

Source builds leave the binaries in the current directory, so run them as `./cyberhudd`
and `./cyberhudctl` in the commands below.

### Boot settings a panel needs

Some panels need a line in the Raspberry Pi boot configuration (`/boot/firmware/config.txt`, or `/boot/config.txt` on older releases) before the kernel can drive them. The Pimoroni HyperPixel 4.0 is one. `cyberhudd` can report and add those lines, then exit:

```sh
# print the lines the panel still needs, one per line
cyberhudd -boot-config pimoroni-hyperpixel-4.0

# add the missing lines (the previous file is kept as a timestamped backup)
sudo cyberhudd -boot-config pimoroni-hyperpixel-4.0 -boot-config-apply

# use a config.txt in another location instead of finding it
cyberhudd -boot-config pimoroni-hyperpixel-4.0 -boot-config-file /path/to/config.txt
```

A panel with no boot requirements prints nothing. These flags have no key in the JSON config file. The Debian package offers the same step during install. Reboot after the change.

## Step 4: First Run

Start the daemon with your panel, for example the Waveshare 1.3-inch HAT:

```sh
sudo cyberhudd -panel waveshare-1.3hat
```

The daemon will:

1. Initialize GPIO, I2C, and display drivers
2. Show boot progress on the first screen (the `systemd` mode) until the host has finished booting, then move it to the dashboard. Other screens start in the menu (if buttons are present) or the dashboard
3. Listen on `/run/cyberhudd/console.sock` for remote commands

**Expected output** (abridged; each line also carries a timestamp and the `[cyberhudd]` prefix):

```
CYBERHUD DAEMON STARTING
  Panel:       waveshare-1.3hat (st7789, 240x240)
  Input:       enabled
STEMMA QT / QWIIC scanner configured (buses: /dev/i2c-1, interval: 2s)
GPIO manager started
DISPLAY INITIALIZED (region system)
  Input:       active (interactive mode)
console socket: /run/cyberhudd/console.sock
```

!!! success "What You'll See"

    On the physical display you will see boot progress, then the **dashboard** (a
    passive system-status view). Open the **menu** (interactive navigation via
    buttons) with your panel's inputs or `cyberhudctl display set`. In the terminal, the line
    `console socket: /run/cyberhudd/console.sock` confirms that the daemon is ready to
    accept commands from `cyberhudctl`.

### Using a Different Display

Specify your panel from [Hardware Identification](hardware.md):

```sh
sudo cyberhudd -panel waveshare-2.2
```

### Using a JSON Config File

Create `/etc/cyberhudd.json` (see [JSON Config Examples](../configuration/json-config.md) for details):

```json
{
  "socket": "/run/cyberhudd/console.sock",
  "i2c": "/dev/i2c-1",
  "scan": "2s",
  "display": {
    "panel": "waveshare-1.3hat"
  }
}
```

Then run:

```sh
sudo cyberhudd -config /etc/cyberhudd.json
```

## Daemon Control

### Start the daemon manually

```sh
sudo cyberhudd -panel waveshare-1.3hat
```

### Start with a specific panel

```sh
sudo cyberhudd -panel waveshare-2.2
```

### Use a JSON config file

```sh
sudo cyberhudd -config /etc/cyberhudd.json
```

### Run in headless mode (no display)

```sh
sudo cyberhudd -nodisplay -panel waveshare-1.3hat
```

### View daemon logs

```sh
sudo journalctl -u cyberhudd.service -f
```

## Next Steps

- Learn to control cyberhud from the terminal: [CLI Usage](cli.md)
- Identify your hardware and supported panels: [Hardware Identification](hardware.md)
- Configure cyberhud with a JSON file: [JSON Config Examples](../configuration/json-config.md)
- Run into issues? Check [Troubleshooting](troubleshooting.md)
