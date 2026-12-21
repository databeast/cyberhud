---
name: style-layout
description: The idiomatic way to lay out a cyberhud display-mode style - bridge construction, font metrics, row solving, and text-cell to pixel placement. Use when writing or editing a Build function under display/modes/*/styles/, positioning sprites or widgets beside text rows, or touching coordinate math (row/column vs pixels, OffsetY, ContentOrigin).
---

# Style Layout

A style owns layout; the renderer owns drawing. `style.ViewData` (display/style/style.go)
is the whole interface between them. Follow this recipe instead of hand-rolling
`ox + i*rowHeight` arithmetic. The reference implementation is
`display/modes/systemd/styles/ladder.go` (`ladderBuild`, `solve`, `placeText`,
`rowBands`); `display/modes/CODINGSTYLE.md` describes how styles are declared
around it.

## Where layout code lives

Every panel has its own declaration and build function, grouped one file per
resolution (e.g. `display/modes/systemd/styles/styles_240x240.go`). The function may call a shared
engine and return its view, call the engine and then add its own sprites or
rows, or skip the shared code entirely and lay the panel out from scratch.
This recipe applies to all three; the shared engine is just the most common
user of it.

## Two coordinate systems - never mix them silently

| Frame | Type | Origin | Used for |
|---|---|---|---|
| TTY block | `layout.TTYX` / `layout.TTYY` | the centred, padded text block | `ViewData.OffsetY`, `LineOffsets`, `CenterX`, `CenterBlockY` |
| World (panel pixels) | plain `int` / `image.Point` | panel top-left | `widgets.Sprite.Position`, widget `Bounds` |

TTY values are distinct types so they cannot be assigned into a world field.
Cross the boundary deliberately with `bridge.TTYToPixel(x, y)`.

## Compositing depth - the text plane is the datum, sprites carry `Z`

The renderer draws the text plane first, at depth 0, then draws sprites in
ascending `widgets.Sprite.Z` order around it. The default `Z: 0` draws a sprite
*on top of* the text (icons, bars, labels decorating a row). A sprite with
`Z < 0` sinks *beneath* the text.

A full-panel backdrop (gradient, fill, frame fill) is **`Z: -1`**. Left at the
default it buries the text under an opaque sprite and the mode renders blank,
with no error. If your text has vanished and a sprite covers the panel, the lever
is the backdrop's `Z`, not the text's position. Within one depth, declaration
order breaks ties.

## Rendered text is ASCII-only - non-ASCII glyphs render as tofu

The bitmap fonts carry ASCII and little else. A non-ASCII character in an
`Items` row or a `textlabel` renders as the missing-glyph box, visible on the
panel as a stray `?` (`"11:29–12:29"` shows as `"11:29?12:29"`). Use ASCII in
any string a style draws:

- `–` / `—` / `→` become `-` / `->`; `·` becomes `-` or `|`.
- `…` becomes `...`, and budget three columns for it.
- `°`, `×`, curly quotes: use ASCII or drop them.

Icons take a different path: the icon font is addressed by codepoint through the
icon widgets, not by typing the character into a text row.

## The recipe

1. **Bridge:** `bridge := ctx.Layout(pct)`. Keep `pct` in one named constant
   (see `clockPaddingPct`) and reuse it for step 5. Do not call
   `layout.NewLayoutBridge` with a different padding for the same view.
2. **Metrics:** measure with `ctx.Metrics(tier)`, or `ctx.DefaultMetrics()` for bare
   rows with no tier. Never use hard-coded row heights or glyph advances - they
   belong to no real font. Emit the same tier you measured.
3. **Solve rows once:** `block := ctx.LayoutRows(pct, []style.RowSpec{{Text, Font: m}})`
   (or `bridge.LayoutRows([]layout.RowInput{{TextLen, Font}})` when you need the raw
   `RowsResult`). Do not compute `(availH - blockH) / 2` or per-row centring by hand;
   `FitRows`/`CenterBlockY`/`CenterX` already do it. Uniform single-font blocks may use
   `CenterBlockY` directly.
4. **Place row-tied sprites with cell helpers:**
   - `bridge.CellToPixel(layout.Cell{Row: r, Col: c}, m)` - world pixel of a character cell's top-left.
   - `bridge.CellRect(layout.Cell{Row: r, Col: c}, m)` - the cell's world rectangle.
   - `bridge.PixelToCell(p, m)` - inverse; `ok` is false outside the content area.
   These are relative to the content origin and do NOT include `OffsetY`. When the
   block is centred, add it: `bridge.CellToPixel(layout.Cell{Row: i, Col: col}, m).Add(image.Pt(0, int(vd.Text.OffsetY)))`.
   Prefer these over `ContentOrigin()` plus manual multiplication.
5. **Return the whole solution in `ViewData.Text`:** the `style.TextBlock` from
   `ctx.LayoutRows` carries `Rows` (each with its own font, `X` and `Height`),
   `OffsetY`, `Spacing`, `Visible` and `PaddingPct` (the same value passed to
   `ctx.Layout`). Return it as is. Re-deriving any of it in the renderer disagrees
   with `OffsetY`. Call `modekit.GuardEmptyItems(&vd)` before returning a view
   that may have no rows (the clock's `adaptiveBuild` does).
6. **Sprite builders take the bridge:** helpers that emit row-aligned sprites accept
   `(bridge layout.LayoutCalculator, m layout.Metrics)`, not `hints` or a bare
   `rowHeight`. Examples: `gpio_control/styles.BuildSprites`, `stemma/styles.BuildSprites`.

## Fitting text: width AND height, never truncate

Pick the tier by trying candidates from the largest down and taking the first
that fits both ways: `ctx.Metrics(tier).Fits(probe, width)` for width, and
`bridge.LayoutRows(inputs).VisibleCount == len(inputs)` for height. Measure
with a probe string as wide as the widest row will ever be (a ticking counter
reserves its widest value), so the block never resizes between frames. If no
tier fits, change the content (shorter labels, fewer rows, a compact form,
or a graphic such as stage pips) rather than cutting text. Never ellipsize:
the fonts are ASCII-only and `...` becomes a missing-glyph box. See systemd's
`solve`.

## Sprites tied to stretched rows

`CellToPixel` assumes rows at the font's own pitch. When the row solver adds
`Spacing`, compute each row's band from the solution instead, starting at the
block origin `bridge.TTYToPixel(x, result.OffsetY)` and stepping by
`RowHeights[i] + Spacing`. Those are exactly the rectangles the renderer draws
the rows in, so a sprite placed in a band (a sweep, an odometer readout, a pip
strip) lines up with its text. See systemd's `rowBands`.

## Per-row fades and backdrops

- `Row.Fade` (set through `RowSpec.Fade`) fades that row's text. The renderer
  realizes it per pixel: a dither dissolve on 1-bit panels, a blend elsewhere.
- A sprite at `Z: -1` draws beneath the text plane (backdrops); the default
  `Z: 0` draws over it (sweeps, readouts). Block rows paint no background band,
  so a backdrop shows through between glyphs.
- A row drawn as a sprite instead (an odometer readout) must leave its row text
  empty, or the text is drawn twice.

## When NOT to use the cell helpers

Pixel-space composition is legitimate and stays as is: centred icons or gauges, pixel
bands, tile grids, and rows with a stretched pitch (for example `gpio` row pitch that
grows to fill the panel). Use `bridge.ContentOrigin()` and `AvailableContentWidth()` /
`AvailableContentHeight()` as the base there. The cell helpers are for rows laid out
at a font's own advance and row height.

## Checklist before finishing

- No `ox + n*rowHeight`, `oy + i*rowHeight`, or `col*glyphAdvance` left that a cell
  helper could express.
- No TTY value assigned to a world field without `TTYToPixel`.
- Measured tier == emitted tier.
- `PaddingPct` set whenever padding is non-zero.
- Text fitted down by tier, never truncated or ellipsized.
- Any full-panel backdrop sprite is `Z: -1`.
- No non-ASCII characters in strings a style draws.
- No clock read in the style: animated values arrive resolved in the snapshot,
  and time-driven widgets get `ctx.FrameTime()` (the zero time on slow panels).
- Run `go build ./...` and the mode's tests (snapshot tests catch positional drift).
- To find usages and blast radius, use graphify (`$G query`, `$G affected`) before grepping.
