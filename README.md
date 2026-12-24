# cyberhud

Adafruit, Waveshare, Elecrow and friends sell cheap SPI/I2C display boards that do nothing on their own — you write the driver, wire up GPIO, and build your own rendering loop before you see a single pixel. CyberHUD is the daemon that skips all of that: plug in the panel, point `cyberhudd` at it, and you get working dashboards, system monitors, and status screens immediately. No Python dependencies, no per-project driver code, no pinout guesswork.

If you've ever bought a display HAT and spent an afternoon fighting Python libraries, broken wikis, and hardcoded GPIO numbers just to show some text on screen — this replaces all of that with a single binary and a one-line config. It isn't a library you build against; it's a running service with a control protocol, so any script or userspace tool can push content to the screen without writing a driver.

## Getting Started

- **[QUICKSTART.md](QUICKSTART.md)** – Identify your display, enable SPI, first run in 15 minutes
- **[CONFIGURATION.md](CONFIGURATION.md)** – Copy-paste JSON configs for common setups, GPIO pin tables

## What It Does

`cyberhudd` is a background daemon that drives SPI/I2C displays on any Linux GPIO device — Raspberry Pi, cyberdeck build, or other embedded board. One screen or three. Interactive with buttons, or passive on a shelf.

- **Instant hardware support** – native drivers for common HATs, generic overrides for any panel on a supported controller chip — no code to write
- **Multi-display** – drive up to 3 panels independently, each with its own mode
- **Display modes** – dashboard, system info, CPU, load, power and battery, storage, thermal, WiFi, USB bench, GPIO status and control, STEMMA/I2C device scanner, gauges, clock, QR codes, pager, ticker, schedule, serial monitor, ZMQ and MQTT message display, image display, on-screen menu, boot progress, mode cycling, and attract-mode screensavers
- **Runtime control** – switch modes, push text, query state via Unix socket or CLI — from your own scripts or userspace tools, no driver code required
- **Input bindings** – each panel declares its buttons and joystick; you bind their press, long press and double press to mode and global actions, or disable input for passive setups
- **I2C scanning** – auto-detects STEMMA QT / QWIIC sensors and breakouts on I2C buses
- **GPIO monitoring** – tracks pin state across the 40-pin header

## Supported Displays

Named panels below get pin/button mappings out of the box. Support is really driven by the controller chip, not the product name — any board using one of these chips works with a generic override, no driver code needed.

### Waveshare

| Panel | Controller | Display | Bus | Input |
|---|---|---|---|---|
| `waveshare-1.3hat` | ST7789 | 240×240 color LCD | SPI | 3 keys + joystick |
| `waveshare-1.44` | ST7735S | 128×128 color LCD | SPI | 3 keys + joystick |
| `waveshare-1.3-oled-hat` | SH1106 | 128×64 mono OLED | SPI | 3 keys + D-pad |
| `waveshare-2.2` | ST7789 | 320×240 color LCD | SPI | none |
| `waveshare-2.23-oled-hat-spi` / `-i2c` | SSD1305 | 128×32 mono OLED | SPI or I2C | none |
| `waveshare-3.5-lcd-a` | ILI9486 | 480×320 color LCD | SPI | none (touch not yet supported) |
| `waveshare-4.26-epaper` | EPD 4.26 | 800×480 mono e-paper | SPI | none |
| `waveshare-triple-screen` | ST7789 + 2×ST7735S | 240×240 + 2×160×80 color LCD | SPI | 2 keys |

### Adafruit

| Panel | Controller | Display | Bus | Input |
|---|---|---|---|---|
| `adafruit-128x64-oled-bonnet` | SSD1306 | 128×64 mono OLED | I2C | 2 buttons + joystick |
| `adafruit-1.3-tft-bonnet` | ST7789 | 240×240 color TFT | SPI | 2 buttons + joystick |
| `adafruit-2.13-ssd1680` | SSD1680 | 122×250 mono e-ink bonnet | SPI | 2 buttons |
| `adafruit-1.14-tft` | ST7789 | 240×135 color TFT | SPI | none |
| `adafruit-1.28-round` | GC9A01A | 240×240 round color IPS | SPI | none |
| `adafruit-1.3-oled-sh1106` | SH1106 | 128×64 mono OLED | SPI | none |
| `adafruit-1.5-oled-ssd1351` | SSD1351 | 128×128 color OLED | SPI | none |
| `adafruit-1.8-tft` | ST7735R | 128×160 color TFT | SPI | none |
| `adafruit-2.4-ili9341` | ILI9341 | 240×320 color TFT | SPI | none (touch not yet supported) |
| `adafruit-2.7-oled-ssd1325` | SSD1325 | 128×64 grayscale OLED | SPI | none |
| `adafruit-1.54-ssd1681` | SSD1681 | 200×200 mono e-ink | SPI | none |
| `adafruit-1.54-ssd1681-tricolor` | SSD1681 | 200×200 black/red/white e-ink | SPI | none |
| `adafruit-2.13-featherwing` | SSD1680 | 250×122 mono e-ink | SPI | none |
| `adafruit-2.13-breakout` | SSD1680 | 250×122 mono e-ink | SPI | none |
| `adafruit-sharp-1.3` | Sharp Memory LCD | 168×144 mono | SPI | none |
| `adafruit-sharp-2.7` | Sharp Memory LCD | 400×240 mono | SPI | none |
| `adafruit-13x9-is31fl3741` | IS31FL3741 | 13×9 RGB LED matrix | I2C | none |
| `adafruit-15x7-charlieplex` | IS31FL3731 | 15×7 LED matrix | I2C | none |
| `adafruit-4120-charlieplex` | IS31FL3731 | 16×8 green LED matrix | I2C | none |

### Pimoroni

| Panel | Controller | Display | Bus | Input |
|---|---|---|---|---|
| `pimoroni-display-hat-mini` | ST7789 | 320×240 color IPS | SPI | 4 buttons |
| `pimoroni-hyperpixel-4.0` | Wayland (DPI) | 480×800 color IPS | DPI | none (touch not yet supported) |

### Generic

| Panel | Controller | Display | Bus | Input |
|---|---|---|---|---|
| `st7789-240x240` | ST7789 | 240×240 color LCD | SPI | none |
| `st7789-240x135` | ST7789 | 240×135 color LCD | SPI | none |
| `st7789-320x240` | ST7789 | 320×240 color LCD | SPI | none |

A board from any vendor that uses one of these controllers can run under the matching panel name with pins and dimensions overridden as needed. See [CONFIGURATION.md](CONFIGURATION.md) for GPIO pin tables and override options, and the [documentation site](https://databeast.github.io/cyberhud/getting-started/hardware/) for hardware identification and a page per panel.

## Building

```sh
go build -o cyberhudd .
# Or build the existing daemon command:
go build -o cyberhudd ./cmd/cyberhudd
go build -o cyberhudctl ./cmd/cyberhudctl
```

Requirements: Go 1.27+, SPI enabled on the Pi, user in `gpio`/`spi`/`i2c` groups.

### Debian package

```sh
make deb VERSION=1.0.0
sudo apt install ./dist/cyberhud_1.0.0-1_arm64.deb
```

The `.deb` installs both binaries, a systemd service, and a `cyberhud` system user. The install asks which panel is attached and writes `/etc/cyberhudd.json`; run `sudo dpkg-reconfigure cyberhud` to change it. See [Systemd Integration](ghpages/docs/configuration/systemd.md). The GitHub Actions workflow at `.github/workflows/deb.yml` builds arm64 and amd64 packages automatically on `v*` tags.

## Running

```sh
sudo ./cyberhudd -panel waveshare-1.3hat
```

On startup, the display shows boot progress until `multi-user.target` is reached, then switches to the dashboard.

### Key flags

| Flag | Default | Description |
|---|---|---|
| `-panel` | none | Panel profile (or `display.panel` in the config file); without one the daemon runs with no display |
| `-config` | | JSON config file (see CONFIGURATION.md) |
| `-nodisplay` | `false` | Headless mode — no LCD |
| `-noinput` | `false` | Passive mode — no buttons |
| `-keyboard` | `false` | Read USB and Bluetooth keyboards (user must be in the `input` group) |
| `-socket` | `/run/cyberhudd/console.sock` | Control socket path |
| `-i2c` | `/dev/i2c-1` | I2C bus(es) for STEMMA QT / QWIIC scanning |
| `-scan` | `2s` | I2C rescan interval |

With `-nodisplay` and a panel, the panel still defines the virtual display state. All display parameters (width, height, MADCTL, offsets, GPIO pins) are overridable via flags. Run `cyberhudd -help` for the full list, or use a JSON config file.

## Control

### cyberhudctl

```sh
cyberhudctl display status                              # see all panels and their modes
cyberhudctl display modes                               # list available modes per panel
cyberhudctl display set main.0 dashboard                # switch by name
cyberhudctl display set 0 gpio                          # switch by index
cyberhudctl display next main.0                         # cycle to next mode
cyberhudctl display ticker set "line one | line two"    # push text to ticker mode
cyberhudctl stemma status                               # show detected STEMMA QT / QWIIC devices
cyberhudctl gpio status                                 # show GPIO pin state
cyberhudctl input bindings                              # show what each panel input does
cyberhudctl input bind BUT1 long global:pause           # hold BUT1 to pause the display
cyberhudctl gpio pins                                   # pin conflict report
```

Regions are addressed using `<surface>.<index>` notation (e.g., `main.0`, `left-aux.0`) or bare integer coordinator indices (`0`, `1`, `2`). Run `cyberhudctl display regions` to see what's available.

### Raw socket

```sh
nc -U /run/cyberhudd/console.sock
```

The protocol is line-oriented text. Every response starts with `OK` or `ERR`. Send `quit` to disconnect.

## Systemd

The packaged service starts automatically. The socket is group-accessible — add users to the `cyberhud` group for `cyberhudctl` access without root.

For custom flags, use a systemd drop-in:

```sh
sudo systemctl edit cyberhudd
```

```ini
[Service]
ExecStart=
ExecStart=/usr/bin/cyberhudd -panel waveshare-2.2
```

## Project Structure

```
cmd/cyberhudd/             daemon entry point
internal/cyberhudd/        daemon implementation
cmd/cyberhudctl/           CLI client
displaymodes/              mode implementations (dashboard, gpio, stemma, clock, etc.)
display/catalog/           mode registry, state tracking, command dispatch
display/surface/           RGBA drawing surface, font rendering
display/widgets/           reusable UI components (icons, borders, progress bars)
hardware/driver/           display controller drivers (ST7789, SSD1680, SH1106, etc.)
hardware/gpio/             GPIO pin manager
hardware/input/            panel input declarations, pin polling, gesture recognition
hardware/panels/           panel definitions, override resolution, pin reporting
runtime/console/           Unix socket server (line protocol)
runtime/inputbindings/     input bindings: targets, global actions, starting bindings
runtime/ui/                region renderer, input dispatch, shutdown mode sync
```

## Writing a Display Mode

The canonical example is [`displaymodes/systemd`](displaymodes/systemd/doc.go). Its `doc.go` maps every part of the pattern (data sampling, animation, styles, policy, tests) to the file that shows it. [`examples/displaymode`](examples/displaymode/doc.go) is a minimal skeleton in the same shape to copy as a starting point, and [`displaymodes/CODINGSTYLE.md`](displaymodes/CODINGSTYLE.md) holds the conventions.

Every supported panel gets its own style declaration and its own build function. A build function may call the mode's shared layout engine and return its view, call the engine and then add its own drawing, or ignore the shared code and lay the panel out from scratch.

To add a mode:

1. Create a package under `displaymodes/<name>/`. In its `init()`, register the instance factory (`displaymodes.RegisterFactory`), the catalog definition (`catalog.Register`) and the console command (`catalog.RegisterCommand`, through `cmdutil.CmdHandler`), and a policy snapshotter so `freeze policy` persists its options.
2. Add a blank import and the mode ID to `expectedModeIDs` in `internal/cyberhudd/display_modes.go`. Startup fails if a registered mode is missing from that list.
3. Add a documentation page at `ghpages/docs/display-modes/<name>.md` and a nav entry in `ghpages/mkdocs.yml`. The page's Options table must match the registered options; `buildtools/doccheck` enforces both.
4. Add a snapshot test that renders every registered style to PNG (and GIFs for animated styles), as `displaymodes/systemd/snapshot_test.go` does.
