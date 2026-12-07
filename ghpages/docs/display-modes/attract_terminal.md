# Attract Terminal

A green phosphor shell types out an intrusion, command by command: a port scan, a password attack, a login, a data grab, and a trace closing in. The log scrolls as it fills, under a progress readout and a blinking REC lamp.

The scene loops: it plays for the dwell, leaves through a piece of old-screen theatre (a CRT tube switching off, a signal tearing apart, a dissolve), and comes back in through another. While it plays it has a phosphor glow and colour fringes, CRT scanlines with a slow rolling band, and the signal glitches now and then.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Visual presentation style; auto picks the best fit for the panel | auto | auto, or any registered style name |
| `dwell` | int | Seconds each run of the scene plays (6-120); slow panels hold the still at least 30 | 20 | 6-120 |
| `glitch` | bool | Tear the scene in and out and burst signal glitches while it plays | true | true, false |
| `chroma` | bool | Colour fringes either side of lit shapes, flaring with each glitch | true | true, false |
| `glow` | bool | Phosphor halo around everything lit | true | true, false |
| `scanlines` | bool | CRT scanlines with a slow rolling band over the whole panel | true | true, false |
| `crt` | bool | Let the scene arrive with the tube warming up and leave with it switching off | true | true, false |

## CLI Examples

Query the current options:

```sh
cyberhudctl display attract_terminal
```

Hold each run for a minute:

```sh
cyberhudctl display attract_terminal dwell=60
```

Keep the scene but drop the glitching:

```sh
cyberhudctl display attract_terminal glitch=false
```

## Panel Compatibility

- **Color TFT**: every effect, in the scene's own palette.
- **Grayscale**: as color, without the colour fringes.
- **Monochrome OLED**: the scene in simplified form, drawn in white on black with dithered fades and transitions. No glow, fringes or scanlines.
- **MonoSlow**: one still at the scene's best moment, in white on black, changed at most every 30 seconds (or `dwell`, if longer).
- **GrayscaleSlow**: the same still in grays, with the phosphor glow.
- **ColorSlow**: the same still in the scene's own palette, with the glow and colour fringes.
- **Small strips and LED matrices**: the scene drops its text and fine detail; panels under about 48 pixels on a side show only the shapes and motion.

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [Attract Modes](attract-modes.md): overview of all attract/screensaver modes
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
