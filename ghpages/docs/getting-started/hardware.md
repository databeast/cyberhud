# Hardware Identification

This page helps you identify your display hardware and find the correct panel name to use with cyberhud. If you haven't assembled your hardware yet, start with the [Setup](setup.md) guide for wiring instructions and first-boot steps.

## Supported Display Panels

Run `cyberhudctl list-panels` (or `cyberhudd -list-panels`) for every panel the build registers; each has its own page in this section. Use the **Panel ID** value as the `-panel` argument or `"panel"` JSON config field.

| Panel ID | Controller | Resolution | Color Mode | Refresh | Inputs |
|----------|------------|------------|------------|---------|--------|
| [`adafruit-1.14-tft`](adafruit-1-14-tft.md) | ST7789 | 240×135 | color | continuous | none |
| [`adafruit-1.28-round`](adafruit-1-28-round.md) | GC9A01A | 240×240 (round) | color | continuous | none |
| [`adafruit-1.3-oled-sh1106`](adafruit-1-3-oled-sh1106.md) | SH1106 | 128×64 | monochrome | continuous | none |
| [`adafruit-1.3-tft-bonnet`](adafruit-1-3-tft-bonnet.md) | ST7789 | 240×240 | color | continuous | keys + joystick |
| [`adafruit-1.5-oled-ssd1351`](adafruit-1-5-oled-ssd1351.md) | SSD1351 | 128×128 | color | continuous | none |
| [`adafruit-1.54-ssd1681`](adafruit-1-54-ssd1681.md) | SSD1681 | 200×200 | monochrome | deferred | none |
| [`adafruit-1.54-ssd1681-tricolor`](adafruit-1-54-ssd1681-tricolor.md) | SSD1681 | 200×200 | color (black/red/white) | deferred | none |
| [`adafruit-1.8-tft`](adafruit-1-8-tft.md) | ST7735R | 128×160 | color | continuous | none |
| [`adafruit-128x64-oled-bonnet`](adafruit-128x64-oled-bonnet.md) | SSD1306 | 128×64 | monochrome | continuous | keys + joystick |
| [`adafruit-13x9-is31fl3741`](adafruit-13x9-is31fl3741.md) | IS31FL3741 | 13×9 | color | continuous | none |
| [`adafruit-15x7-charlieplex`](adafruit-15x7-charlieplex.md) | IS31FL3731 | 15×7 | grayscale | continuous | none |
| [`adafruit-2.13-breakout`](adafruit-2-13-breakout.md) | SSD1680 | 250×122 | monochrome | deferred | none |
| [`adafruit-2.13-featherwing`](adafruit-2-13-featherwing.md) | SSD1680 | 250×122 | monochrome | deferred | none |
| [`adafruit-2.13-ssd1680`](adafruit-2-13-ssd1680.md) | SSD1680 | 122×250 | monochrome | deferred | keys |
| [`adafruit-2.4-ili9341`](adafruit-2-4-ili9341.md) | ILI9341 | 240×320 | color | continuous | none |
| [`adafruit-2.7-oled-ssd1325`](adafruit-2-7-oled-ssd1325.md) | SSD1325 | 128×64 | grayscale | continuous | none |
| [`adafruit-4120-charlieplex`](adafruit-4120-charlieplex.md) | IS31FL3731 | 16×8 | grayscale | continuous | none |
| [`adafruit-sharp-1.3`](adafruit-sharp-1-3.md) | Sharp Memory LCD | 168×144 | monochrome | continuous | none |
| [`adafruit-sharp-2.7`](adafruit-sharp-2-7.md) | Sharp Memory LCD | 400×240 | monochrome | continuous | none |
| [`pimoroni-display-hat-mini`](pimoroni-display-hat-mini.md) | ST7789 | 320×240 | color | continuous | keys |
| [`pimoroni-hyperpixel-4.0`](pimoroni-hyperpixel-4-0.md) | Wayland (DPI) | 480×800 | color | continuous | none |
| [`st7789-240x135`](st7789-240x135.md) | ST7789 | 240×135 | color | continuous | none |
| [`st7789-240x240`](st7789-240x240.md) | ST7789 | 240×240 | color | continuous | none |
| [`st7789-320x240`](st7789-320x240.md) | ST7789 | 320×240 | color | continuous | none |
| [`waveshare-1.3-oled-hat`](waveshare-1-3-oled-hat.md) | SH1106 | 128×64 | monochrome | continuous | keys + joystick |
| [`waveshare-1.3hat`](waveshare-1-3hat.md) | ST7789 | 240×240 | color | continuous | keys + joystick |
| [`waveshare-1.44`](waveshare-1-44-lcd-hat.md) | ST7735S | 128×128 | color | continuous | keys + joystick |
| [`waveshare-2.2`](waveshare-2-2.md) | ST7789 | 320×240 | color | continuous | none |
| [`waveshare-2.23-oled-hat-i2c`](waveshare-2-23-oled-hat.md) | SSD1305 | 128×32 | monochrome | continuous | none |
| [`waveshare-2.23-oled-hat-spi`](waveshare-2-23-oled-hat.md) | SSD1305 | 128×32 | monochrome | continuous | none |
| [`waveshare-3.5-lcd-a`](waveshare-3-5-lcd-a.md) | ILI9486 | 480×320 | color | continuous | none |
| [`waveshare-4.26-epaper`](waveshare-4-26-epaper.md) | EPD4in26 | 800×480 | monochrome | deferred | none |
| [`waveshare-triple-screen`](waveshare-triple-screen.md) | ST7789 + 2×ST7735S | 240×240 (main) + 2×160×80 (aux) | color | continuous | keys |

### Column Definitions

- **Controller**: The display controller chip driving the panel hardware.
- **Resolution**: Native pixel dimensions (width×height). For multi-screen panels, each screen's resolution is listed.
- **Color Mode**: `color` for RGB/full-color TFT, `monochrome` for single-bit (B/W or B/W/R e-ink, OLED), `grayscale` for PWM-driven LED matrices.
- **Refresh**: `continuous` for panels that accept frame updates at any time; `deferred` for e-paper panels that batch updates with a visible refresh cycle.
- **Inputs**: `keys` = buttons; `joystick` = directions and press; `keys + joystick` = both; `none` = no onboard input hardware.

### Input Details

Panels with inputs declare them by input ID. You bind each input's gestures to actions; see [Input Bindings](../configuration/input-bindings.md).

| Panel ID | Inputs |
|----------|--------|
| `adafruit-1.3-tft-bonnet` | `UP`, `DOWN`, `OK`, `BUT1`, `BUT2`, `LEFT`, `RIGHT` |
| `adafruit-128x64-oled-bonnet` | `UP`, `DOWN`, `OK`, `BUT1`, `BUT2`, `LEFT`, `RIGHT` |
| `adafruit-2.13-ssd1680` | `BUT1`, `BUT2` |
| `pimoroni-display-hat-mini` | `BUT1` … `BUT4` (buttons A, B, X, Y) |
| `waveshare-1.3-oled-hat` | `UP`, `DOWN`, `OK`, `BUT1`, `BUT2`, `BUT3`, `LEFT`, `RIGHT` |
| `waveshare-1.3hat` | `UP`, `DOWN`, `OK`, `BUT1`, `BUT2`, `BUT3`, `LEFT`, `RIGHT` |
| `waveshare-1.44` | `UP`, `DOWN`, `OK`, `BUT1`, `BUT2`, `BUT3`, `LEFT`, `RIGHT` |
| `waveshare-triple-screen` | `BUT1`, `BUT2` |

## Planned / Future Hardware Support

The following panels are confirmed targets but are **not yet implemented** — they are listed here for planning only and cannot be selected with `-panel` today. They are all 6-colour "Spectra 6 / E6" ACeP e-paper Pi HATs, which need a new palette-quantizing e-paper driver (mapping full-colour frames to the six fixed inks — black, white, red, green, blue, yellow — with dithering) that does not exist in the panel registry yet.

| Device | Form factor | Resolution | PPI | SKU | Status |
|--------|-------------|------------|-----|-----|--------|
| Pimoroni Inky Impression 4.0" | Pi HAT | 640 × 400 | 180 | PIM789 | planned |
| Pimoroni Inky Impression 7.3" | Pi HAT | 800 × 480 | 127 | PIM773 | planned |
| Pimoroni Inky Impression 13.3" | Pi HAT | 1600 × 1200 | 150 | PIM774 | planned |
| Waveshare 3.6" E6 HAT+ | Pi HAT | 640 × 400 | — | — | planned |
| Waveshare 4" E6 HAT+ | Pi HAT | 640 × 400 | — | — | planned |
| Waveshare 13.3" E6 HAT+ | Pi HAT | 1600 × 1200 | — | — | planned |

These are tracked for a future Spectra 6 driver milestone. Until that lands, there is no panel ID for them and the daemon cannot drive them.

## Hardware Identification Commands

Use the `cyberhudctl` CLI to discover and identify hardware:

### List all available display modes

```sh
cyberhudctl display modes
```

This prints every available display mode registered in the mode catalog.

### Check current display status

```sh
cyberhudctl display status
```

Shows the current state of all configured display regions, including active modes and available alternatives.

## Choosing a Panel

- **If your display has buttons or a joystick**, use the matching HAT panel (e.g., `waveshare-1.3hat`). Its inputs then drive the actions you bind.
- **If your display has no buttons**, use a display-only panel (e.g., `waveshare-2.2`, `st7789-240x240`). The daemon runs a passive dashboard and you control it via [CLI](cli.md).
- **If you have multiple displays**, use the `waveshare-triple-screen` panel and address each screen independently. See [Regions](regions.md) for how to target individual screens.

## Custom GPIO Wiring

If your panel uses different GPIO pins than the default, override them at startup:

```sh
sudo ./cyberhudd \
  -panel waveshare-2.2 \
  -display-dc GPIO25 \
  -display-rst GPIO27 \
  -display-bl GPIO24
```

For full GPIO pin mapping details, see [Pin Assignments](../reference/pin-assignments.md).

## Next Steps

- Ready to set up? Follow the [Setup](setup.md) guide
- Once running, control your cyberhud from the terminal: [CLI Usage](cli.md)
- Persist your settings with a [JSON config file](../configuration/json-config.md)
- Running into issues? See [Troubleshooting](troubleshooting.md)
