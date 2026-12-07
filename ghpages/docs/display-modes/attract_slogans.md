# Attract Slogans

The slogans mode shows retro-futurist one-liners, one at a time, set as large as the panel allows over a rolling synthwave horizon. Each slogan arrives and leaves through a different piece of old-screen theatre: decrypting out of scrambled glyphs, typing out behind a block cursor, a CRT tube warming up from a dot, a neon tube striking, a scanning beam, or a signal tearing apart. While a slogan is held it is shaded like an 80s chrome logo with a phosphor glow and colour fringes, under CRT scanlines with a slow rolling band, and the signal glitches now and then.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Visual presentation style; auto picks the best fit for the panel | auto | auto, or any registered style name |
| `palette` | string | Color scheme for the slogans and horizon | sunset | sunset, amber, green, chrome |
| `order` | string | Shuffle the slogans or show them in list order | shuffle | shuffle, sequential |
| `dwell` | int | Minimum seconds each slogan is held (2-60); long slogans hold longer | 6 | 2-60 |
| `glitch` | bool | Tear slogans in and out and burst signal glitches while one is held | true | true, false |
| `chroma` | bool | Colour fringes either side of the text, flaring with each glitch | true | true, false |
| `glow` | bool | Breathing phosphor halo around the text | true | true, false |
| `scanlines` | bool | CRT scanlines with a slow rolling band over the whole panel | true | true, false |
| `crt` | bool | Let slogans arrive with the tube warming up and leave with it switching off | true | true, false |

The horizon is the mode's default [wallpaper](../configuration/wallpaper.md) (`wallpaper=horizon`), drawn in the palette's color; every `wallpaper_*` key applies, and `wallpaper=none` turns it off.

## Palettes

- **sunset**: pale gold to orange to hot pink, over a hot pink horizon with a gold sun.
- **amber**: an amber terminal tube.
- **green**: a green phosphor tube.
- **chrome**: white to steel with a chrome logo's hard horizon line across the letters, over a steel-blue horizon.

## CLI Examples

Query the current options:

```sh
cyberhudctl display attract_slogans
```

Amber tube, slogans in list order, held at least ten seconds:

```sh
cyberhudctl display attract_slogans palette=amber order=sequential dwell=10
```

Keep the chrome but drop the glitching:

```sh
cyberhudctl display attract_slogans glitch=false
```

## Panel Compatibility

- **Color TFT**: every effect. Slogans are shaded through the palette gradient with a glow, a dark keyline, colour fringes and scanlines, over the horizon with its striped sun.
- **Grayscale**: as color, without the colour fringes.
- **Monochrome OLED**: white text with dithered fades and transitions; the horizon floor is drawn in solid dots without the sun, and the text keeps a dark keyline over it. No glow, fringes or scanlines.
- **MonoSlow**: one still slogan at a time in white, over the still horizon floor, changed at most every 30 seconds (or `dwell`, if longer).
- **GrayscaleSlow**: the same still in grays, with the glow and the striped sun.
- **ColorSlow**: the same still in the palette's colours, with the glow, colour fringes and the striped sun.
- **Small strips and LED matrices**: a slogan too long to set whole scrolls past as a marquee. Panels under 48 pixels on a side get the bare text with no horizon.

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [Attract Modes](attract-modes.md): overview of all attract/screensaver modes
- [Wallpaper](../configuration/wallpaper.md): the horizon and other wallpaper types
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
