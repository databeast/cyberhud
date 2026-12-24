# Border Frame

Every display mode can draw a decorative border frame around the panel edge. The frame is configured with the same `border_*` keys on every mode, and drawn by the display framework rather than by the mode, so it looks and behaves the same everywhere.

## Options

--8<-- "_generated/options/_border.md"

## `auto`: let the display mode decide

Every key accepts `auto`, and every key starts there. `auto` means you have not set the key, so the display mode decides. Each key resolves on its own, first match wins:

1. The value you set for that mode.
2. The default of the mode's active style. Some styles are designed with a frame, such as the mono-slow poster styles and the dashboard hero.
3. The mode's own default. For example, the clock turns its rounded frame on for monochrome panels.
4. The global default: border off; background layer, `sharp` theme, white, no effects.

Setting a key back to `auto` clears your value. Only values you set are saved by `freeze policy`, so a mode or style can improve its defaults later without your saved config pinning the old ones.

## Examples

Turn the frame on for the clock, in amber, with the scan animation:

```bash
cyberhudctl display clock border=true border_color=amber border_animation=scan
```

Put the dashboard's frame above its content, and give it a gradient:

```bash
cyberhudctl display dashboard border_layer=foreground border_gradient=amber,red
```

Configure whichever mode is active on a region:

```bash
cyberhudctl display config main.0 border=true border_theme=circuit
```

Hand the decision back to the mode:

```bash
cyberhudctl display clock border=auto border_color=auto
```

## Panel behavior

- The frame is 8 pixels thick, or 20 pixels with `border_inner`. Panels smaller than 16×16 pixels draw no frame.
- On monochrome panels the frame is plain white: gradients and glow need gray levels the panel does not have.
- Animations run only on fast-refresh panels. Slow panels show the frame still.
- On a fast panel, a mode with an animated frame renders at the animation rate, so the animation plays smoothly even in a mode that otherwise redraws once a second. Slow panels keep their mode's own rate.
- The frame is an overlay. It does not shrink the content area; each mode decides whether to keep its content clear of the frame (the image mode, for example, insets the picture).
- Switching a region to another mode restarts the frame, so the `reveal` animation plays again.
