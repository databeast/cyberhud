# Waveshare 1.3" LCD HAT

The Waveshare 1.3-inch LCD HAT is a 240×240 color display based on the ST7789 controller. It communicates over SPI and includes three physical buttons (KEY1–KEY3) plus a 5-way joystick (up, down, left, right, press).

CyberHUD provides a single panel definition for this board.

## Quick Start

=== "CLI"

    ```sh
    sudo ./cyberhudd -panel waveshare-1.3hat
    ```

=== "JSON config"

    In your `/etc/cyberhudd.json`:

    ```json
    {
      "display": {
        "panel": "waveshare-1.3hat"
      }
    }
    ```

## Display Characteristics

| Property | Value |
|----------|-------|
| Resolution | 240 × 240 pixels |
| Color format | RGB565 |
| Controller | ST7789 |
| Interface | SPI |
| Input | 3 buttons + 5-way joystick |

## Pin Assignments

--8<-- "_generated/pins/waveshare-1-3hat.md"

SPI communication uses `/dev/spidev0.0` (CE0).

## Input Details

| Input ID | Label | GPIO Pin |
|----------|-------|----------|
| `UP` | Joystick up | GPIO6 |
| `DOWN` | Joystick down | GPIO19 |
| `OK` | Joystick press | GPIO13 |
| `BUT1` | KEY1 | GPIO21 |
| `BUT2` | KEY2 | GPIO20 |
| `BUT3` | KEY3 | GPIO16 |
| `LEFT` | Joystick left | GPIO5 |
| `RIGHT` | Joystick right | GPIO26 |

All inputs are active-low with internal pull-ups enabled by the HAT hardware. Bind them to actions as described in [Input Bindings](../configuration/input-bindings.md). Until you do, `UP` and `DOWN` switch to the previous and next mode, and the other inputs, in the order listed, run the current mode's actions.

## Troubleshooting

CyberHUD emits detailed diagnostic logs during panel initialization. Check them with:

```sh
sudo journalctl -u cyberhudd.service -n 50
```

### Common Issues

| Symptom | Likely Cause | Fix |
|---------|-------------|-----|
| `spi device ... open=error` | SPI not enabled on the Raspberry Pi | Run `sudo raspi-config` → Interface Options → SPI → Enable, then reboot |
| Display is white/blank but backlight is on | DC or RST pin not accessible, or wrong panel name | Verify GPIO25 and GPIO27 are not claimed by another overlay; check panel name spelling |
| Colors appear inverted (BGR vs RGB) | MADCTL mismatch for your panel batch | Override MADCTL in JSON config to adjust color order bit |
| Image is offset or clipped at edges | X/Y offset mismatch for your panel batch | Override `display.x_offset` and `display.y_offset` in JSON config |

## Related Pages

- [Hardware Identification](hardware.md) — find your panel name
- [Pin Assignments](../reference/pin-assignments.md) — custom pin overrides
- [JSON Config Examples](../configuration/json-config.md) — full configuration file setup
