# Attract Fireplace

The fireplace mode fills the panel with a roaring fire. The flames curl and lick upward from a white-hot base, shading from dark red through orange and yellow. The fire starts well alight, builds to a roar, settles back toward embers and builds again, endlessly.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/attract_fireplace/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Options

--8<-- "_generated/options/attract_fireplace.md"

The last five are the attract kit's effect switches. They are off by default, so the mode keeps its own look; switch any on to add it. The mode plays continuously, so `crt` and `glitch` only shape how it first arrives, and `glitch` adds occasional signal glitches while it plays.

## Policy Fields

| Field | Type | Range | Default | Description |
|-------|------|-------|---------|-------------|
| Speed | float64 | [0.1, 10.0] | 1.0 | Flame speed multiplier |
| Intensity | float64 | [0.1, 1.0] | 0.8 | Flame height and heat |
| Cycle | float64 | [10, 600] | 90 | Seconds for one build, roar and die-back cycle |

## CLI Examples

Query current fireplace policy settings:

```sh
cyberhudctl display attract_fireplace
```

Set a lower, calmer fire that cycles every five minutes:

```sh
cyberhudctl display config 0 intensity=0.4 cycle=300
```

## Panel Compatibility

- **Color TFT** — flames shaded through a heat ramp from dark red to a white-hot core. This is the ideal panel type for the fireplace.
- **Grayscale** — the same heat ramp as luminance.
- **Monochrome OLED** — the heat is rendered as an ordered dither, so a hotter flame is a denser stipple of lit pixels.
- **MonoSlow**: a still of the fire at its peak, dithered to black and white.
- **GrayscaleSlow**: a still of the fire at its peak, as luminance.
- **ColorSlow**: a still of the fire at its peak, in colour.

Larger panels compute the fire in blocks of two or three pixels, which keeps the cost down without changing how it looks.

### Slow Refresh Behavior

On slow-refresh panels the fireplace draws a single frame of the fire at its peak and holds it. The frame stays identical after that, so the panel is not repainted until the policy changes.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Attract Modes](attract-modes.md) — overview of all attract/screensaver modes

<!-- snapshot-gallery:start -->
<!-- snapshot-gallery:end -->
