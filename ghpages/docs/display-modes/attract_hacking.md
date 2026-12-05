# Attract Hacking

The hacking mode plays a random run of short scenes about breaking into things: a green phosphor shell typing out an intrusion, a tape deck, a paper tape reader, a mainframe front panel, a wall of churning hex with a password being cracked, a pile of alarm pop-ups, a retinal scan, a flight down a firewall tunnel, a node map, an ICE-breaking program working through layers of defence, a drone's targeting view, a rain-slicked neon street, a neon skyline, and a containment-lab monitor. The scenes mix cassette-futurism, over-the-top movie hacking and near-future cyberpunk.

Each scene arrives and leaves through a piece of old-screen theatre: a CRT tube warming up from a dot, a signal tearing in, a neon tube flickering on, or a dissolve. While a scene plays it has a phosphor glow and colour fringes, CRT scanlines with a slow rolling band, and the signal glitches now and then. Scenes never repeat back to back, and every scene plays once per round in a fresh order.

## Options

| Key | Type | Description | Default | Allowed Values |
|-----|------|-------------|---------|----------------|
| `style` | string | Visual presentation style; auto picks the best fit for the panel | auto | auto, or any registered style name |
| `flavor` | string | Which mood of scene to play: any, retro, hollywood or edge | any | any, retro, hollywood, edge |
| `dwell` | int | Seconds each scene plays (6-120); slow panels hold a scene at least 30 | 20 | 6-120 |
| `glitch` | bool | Tear scenes in and out and burst signal glitches while one plays | true | true, false |
| `chroma` | bool | Colour fringes either side of lit shapes, flaring with each glitch | true | true, false |
| `glow` | bool | Phosphor halo around everything lit | true | true, false |
| `scanlines` | bool | CRT scanlines with a slow rolling band over the whole panel | true | true, false |
| `crt` | bool | Let scenes arrive with the tube warming up and leave with it switching off | true | true, false |

## Scenes

- **retro** (cassette-futurism): `terminal`, a green phosphor shell typing an intrusion; `reels`, a tape deck with turning reels, a counter and a level meter; `punchtape`, a paper tape feeding past a read head while the message it encodes types out; `frontpanel`, a mainframe operator console of counting LEDs and flipping switches that ends in HALT.
- **hollywood**: `hexcrack`, a wall of hex with a password brute-forced out of it; `popups`, alarm windows piling up until ACCESS GRANTED; `biometric`, a retinal scan that fails once and then matches; `imin`, a wall of editor windows all typing at once until one line is left; `flythrough`, a flight down a wireframe tunnel through firewall gates to the core.
- **edge** (near-future cyberpunk): `netmap`, a node map with a route traced hop by hop; `skyline`, a neon city against a synthwave horizon; `icebreaker`, a breaker program cracking layer after layer of hostile ICE; `dronehud`, a night-vision drone view with a reticle locking onto a target; `neonstreet`, flickering neon over a wet street with rain and reflections; `biohazard`, a containment-lab monitor with a heartbeat trace and gauges that ends in a flatline.

Each scene has its own palette.

## CLI Examples

Query the current options:

```sh
cyberhudctl display attract_hacking
```

Only the cassette-futurism scenes, each held for a minute:

```sh
cyberhudctl display attract_hacking flavor=retro dwell=60
```

Keep the scenes but drop the glitching:

```sh
cyberhudctl display attract_hacking glitch=false
```

## Panel Compatibility

- **Color TFT**: every effect, in each scene's own palette.
- **Grayscale**: as color, without the colour fringes.
- **Monochrome OLED**: every scene in simplified form, drawn in white on black with dithered fades and transitions. No glow, fringes or scanlines.
- **E-Ink**: one still scene at a time, at its best moment, changed at most every 30 seconds (or `dwell`, if longer).
- **Small strips and LED matrices**: scenes drop their text and fine detail; panels under about 48 pixels on a side show only the shapes and motion.

## Related Pages

- [Display Modes](index.md): overview of all available modes
- [Attract Modes](attract-modes.md): overview of all attract/screensaver modes
- [Getting Started: CLI Usage](../getting-started/cli.md): introduction to `cyberhudctl` commands

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
