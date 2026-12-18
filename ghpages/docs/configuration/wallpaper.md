# Wallpaper

Every display mode can draw a wallpaper: a faint background beneath everything else on the panel, including a background [border frame](border-frame.md). The wallpaper is configured with the same `wallpaper_*` keys on every mode and drawn by the display framework rather than by the mode, so it looks and behaves the same everywhere.

## Types

A mode shows one wallpaper type at a time.

| Type | Look |
|------|------|
| `none` | No wallpaper. |
| `grid` | A grid of faint lines drifting slowly down and to the right. |
| `shimmer` | Sparse motes twinkling in and out. Fast-refresh panels only. |
| `gradient` | A soft color gradient that slowly breathes (dims and returns). |
| `grid-shimmer` | The grid with a warm shimmer over it: the systemd mode's floor. |
| `horizon` | A synthwave horizon: a perspective grid floor rolling toward the viewer under a striped sun shading from gold to the wallpaper color. Mono panels get the floor without the sun. The slogans mode's backdrop. |

`grid-shimmer` is a *virtual* type: several renders combined under one name. New virtual types can be added the same way.

## Options

--8<-- "_generated/options/_wallpaper.md"

## `auto`: let the display mode decide

Every key accepts `auto`, and every key starts there: the display mode decides. Each key resolves on its own, first match wins:

1. The value you set for that mode.
2. The default of the mode's active style.
3. The mode's own default. For example, systemd draws `grid-shimmer` in its accent.
4. The global default: no wallpaper; when a type is chosen, it draws in the mode's accent at its tuned intensity, animated.

Setting a key back to `auto` clears your value. Only values you set are saved by `freeze policy`.

The wallpaper and the border frame each have their own color key. They share a color only when both are set to `accent`.

## Examples

Give the clock a drifting grid:

```bash
cyberhudctl display clock wallpaper=grid
```

A radial gradient from amber to red behind the dashboard, a little stronger than designed:

```bash
cyberhudctl display dashboard wallpaper=gradient wallpaper_gradient=amber,red wallpaper_gradient_style=radial wallpaper_intensity=150
```

Turn systemd's floor off:

```bash
cyberhudctl display systemd wallpaper=none
```

## Panel behavior

- On monochrome panels the wallpaper draws in white, as an ordered dither of fully on or off pixels: a faint shade would otherwise vanish.
- On slow panels the wallpaper shows its settled frame, and `shimmer` is not drawn at all: a frozen noise field reads as dirt.
- The wallpaper never changes a mode's layout. Modes can check whether one is active.
