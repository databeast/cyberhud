# Pimoroni Display HAT Mini

The [Pimoroni Display HAT Mini](https://shop.pimoroni.com/products/display-hat-mini) is a 2.0" 320×240 IPS colour LCD (ST7789 controller, SPI) on a Raspberry Pi HAT, with four face buttons (A, B, X, Y), an RGB LED and a Qw/ST connector. It plugs straight onto the Pi's 40-pin header with a fixed pinout — no wiring needed.

CyberHUD provides a single panel definition for this board.

## Quick Start

=== "CLI"

    ```sh
    sudo ./cyberhudd -panel pimoroni-display-hat-mini
    ```

=== "JSON config"

    In your `/etc/cyberhudd.json`:

    ```json
    {
      "display": {
        "panel": "pimoroni-display-hat-mini"
      }
    }
    ```

The display is wired to SPI0 chip-select CE1, so the panel opens `SPI0.1` automatically. Enable SPI first with `sudo raspi-config` → Interface Options → SPI.

## Display Characteristics

| Property | Value |
|----------|-------|
| Resolution | 320 × 240 pixels |
| Color format | RGB565 |
| Controller | ST7789 |
| Interface | SPI (SPI0, CE1) |
| Input | 4 buttons (A, B, X, Y) |

## Pin Assignments

This is a HAT with a fixed pinout — the GPIOs below are wired on the board and need no configuration.

| Function | GPIO Pin | Notes |
|----------|----------|-------|
| SPI SCLK / MOSI / CS | SPI0 (CE1, GPIO7) | Display data; the SPI device is `SPI0.1` |
| DC (Data/Command) | GPIO9 | High = data, Low = command. Shares the pin with SPI0 MISO, which the write-only display does not use |
| Backlight | GPIO13 | High = on |
| RST (Reset) | GPIO23 | Not wired on the HAT; reset is handled by the controller's SPI software reset |

The HAT has no reset line, so CyberHUD relies on the ST7789's software reset during initialization. The RST entry is an unused-GPIO stand-in that the driver requires. If another HAT or device uses GPIO23, point `display.rst` at a different free GPIO. The onboard RGB LED (GPIO17, GPIO27, GPIO22) is not used by CyberHUD.

## Buttons & Joystick

The four buttons are on fixed GPIOs (active-low, with pull-ups), usable by the input-driven modes (menu, pager, GPIO control). The HAT has no joystick.

| Button | GPIO Pin | Action |
|--------|----------|--------|
| A | GPIO5 | Select (primary) |
| B | GPIO6 | Back (secondary) |
| X | GPIO16 | Up |
| Y | GPIO24 | Down |

## Troubleshooting

CyberHUD emits detailed diagnostic logs during panel initialization. Check them with:

```sh
sudo journalctl -u cyberhudd.service -n 50
```

### Common Issues

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| `spi device ... open=error` | SPI not enabled on the Raspberry Pi | Run `sudo raspi-config` → Interface Options → SPI → Enable, then reboot |
| Backlight on but screen is blank | Wrong SPI chip-select | Confirm the panel opens `SPI0.1`; do not pass `-spi SPI0.0` |
| Image is upside down or mirrored | MADCTL mismatch for your mounting | Override MADCTL (`display.madctl`): `0x20` for the standard orientation, `0xE0` for rotated 180° |
| Colors appear swapped (BGR vs RGB) | MADCTL colour-order bit | Set the `0x08` bit in `display.madctl` |
| Buttons do nothing | Input not enabled, or a pin claimed by another device | Confirm no other HAT/overlay uses GPIO5/6/16/24 |

## Related Pages

- [Hardware Identification](hardware.md) — find your panel name
- [Pin Assignments](../reference/pin-assignments.md) — custom pin overrides
- [JSON Config Examples](../configuration/json-config.md) — full configuration file setup
