# Border Frame

Every display mode can draw a decorative border frame around the panel edge. The frame is configured with the same `border_*` keys on every mode, and drawn by the display framework rather than by the mode, so it looks and behaves the same everywhere.

## Options

| Key | Type | Description | Default | Values |
|-----|------|-------------|---------|--------|
| border | bool | Show the border frame. | auto | true, false, auto |
| border_layer | string | Draw the border beneath everything (`background`) or above everything (`foreground`). | auto | background, foreground, auto |
| border_theme | string | Border tile theme. | auto | circuit, double-line, hex, rounded, sharp, auto |
| border_color | string | Border color from the shared palette, or `accent` to use the display mode's accent color. | auto | amber, cyan, emerald, green, red, white, accent, auto |
| border_gradient | string | Two to eight comma-separated colors swept around the frame (overrides `border_color`), or `none`. | auto | none, or e.g. `amber,red` |
| border_glow | int | Glow radius in pixels, 0 to 32 (0 = off). | auto | 0–32, auto |
| border_inner | bool | Draw a second border inset inside the first. | auto | true, false, auto |
| border_accents | bool | Draw accent tiles at the corners. | auto | true, false, auto |
| border_notches | int | Pixels between ticker notches along the frame, 0 to 64 (0 = off). | auto | 0–64, auto |
| border_animation | string | Border animation on fast-refresh panels. | auto | none, pulse, scan, flash, reveal, auto |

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
- The frame is an overlay. It does not shrink the content area; each mode decides whether to keep its content clear of the frame (the image mode, for example, insets the picture).
- Switching a region to another mode restarts the frame, so the `reveal` animation plays again.
