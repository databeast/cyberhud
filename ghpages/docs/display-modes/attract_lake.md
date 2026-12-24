# Attract Lake Rain

The lake rain mode shows raindrops falling on a lake at night. Each drop sends out a ring that spreads, widens and fades. Neon sign reflections lie on the water, and the rings bend and shimmer them as they pass. Rings crossing each other add their bends together, and each crest catches a pale glint.

<!-- snapshot-hero:start -->
<figure class="mode-hero">
  <img src="../img/attract_lake/color-fast-240x240.gif" alt="Animated preview of this display mode" width="240" height="240" style="width:min(100%,480px)">
</figure>
<!-- snapshot-hero:end -->


## Options

--8<-- "_generated/options/attract_lake.md"

The last five are the attract kit's effect switches. They are off by default, so the rain is the whole picture; switch any on to add it.

## Policy Fields

| Field | Type | Range | Default | Description |
|-------|------|-------|---------|-------------|
| Intensity | float64 | [0.1, 1.0] | 0.5 | How hard it rains, from a few drops to a downpour |

## CLI Examples

Query the current policy values:

```sh
cyberhudctl display policy attract_lake
```

Make it a downpour:

```sh
cyberhudctl display config 0 intensity=1.0
```

## Panel Compatibility

- **Color TFT** — the full scene: neon reflections bent by the rings, with glints on the crests.
- **Grayscale** — the rings alone, as bright crests on black. There is no reflection to bend.
- **Monochrome OLED** — the rings alone, each crest either lit or dark.
- **MonoSlow**, **GrayscaleSlow**, **ColorSlow**: one fixed moment of the rain, held without repainting.

### Slow Refresh Behavior

On slow-refresh panels the mode draws one still moment of the rain and holds it, instead of animating, so the panel never has to repaint.

## Related Pages

- [Display Modes](index.md) — overview of all available modes
- [Getting Started: CLI Usage](../getting-started/cli.md) — introduction to `cyberhudctl` commands
- [Attract Modes](attract-modes.md) — overview of all attract/screensaver modes

<!-- snapshot-gallery:start -->
## Snapshots

<!-- snapshot-gallery:end -->
