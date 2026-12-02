package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/ticker/source"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/borderframe"
)

// Bespoke BuildFn for the polished monochrome slow-refresh 800×480 e-ink style.
func monoSlow800x480Build(snap source.TickerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	hints := ctx.Hints()

	// Step 1 (Guard): LayoutBridge with PaddingPct:2, early return for zero dims.
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 2})
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}

	// Step 2 (Borderframe): Theme "sharp", e-ink safe.
	frameCfg := borderframe.Config{
		Bounds: image.Rect(0, 0, hints.PixelWidth, hints.PixelHeight),
		Theme:  "sharp",
	}
	frameSprite := borderframe.Render(frameCfg)
	var sprites []widgets.Sprite
	if frameSprite != nil {
		sprites = append(sprites, *frameSprite)
	}

	// Step 3 (Tier resolution): TierNormal for content rows, TierLarge for empty state.
	normalEntry := ctx.Entry(tiercatalog.TierNormal)

	// Step 4 (Row assembly): extract text from directives; ignore ScrollOffset and StripSprites.
	lines := make([]string, len(snap.Directives))
	for i, d := range snap.Directives {
		lines[i] = d.Text
	}

	// Empty state: single "(no feed)" row at TierLarge with full pipeline applied.
	if len(lines) == 0 {
		emptyText := "(no feed)"

		// Fit: size the message down from TierLarge until it fits whole rather
		// than truncating it.
		emptyTier := ctx.FitTierOrSmallest(emptyText, bridge.AvailableContentWidth(), tiercatalog.TierLarge)

		// Horizontal centering
		offsetX := bridge.CenterX(len([]rune(emptyText)), ctx.Metrics(emptyTier))

		// Vertical centering
		blockHeight := ctx.Entry(emptyTier).RowHeight
		offsetY := layout.TTYY((bridge.AvailableContentHeight() - blockHeight) / 2)
		if offsetY < 0 {
			offsetY = 0
		}

		return style.ViewData{
			PaddingPct: 2,
			Items:       []string{emptyText},
			Tiers:       []tiercatalog.Tier{emptyTier},
			LineOffsets: []layout.TTYX{offsetX},
			OffsetY:     offsetY,
			
			Sprites:     sprites,
		}
	}

	// Step 5 (Adaptive fitting — flat): all lines at TierNormal, no GroupGap.
	rowHeight := normalEntry.RowHeight
	if rowHeight <= 0 {
		rowHeight = 10
	}
	maxRows := bridge.AvailableContentHeight() / rowHeight
	if maxRows > 0 && len(lines) > maxRows {
		lines = lines[:maxRows]
	}

	// Step 6 (Clip): feed lines are arbitrary text at one uniform tier, so a line
	// wider than the panel is clipped exactly at the edge (exact pixel width, no
	// ellipsis — the bitmap fonts render U+2026 as tofu).
	if cw := bridge.AvailableContentWidth(); cw > 0 {
		m := ctx.Metrics(tiercatalog.TierNormal)
		if m.Usable() {
			for i := range lines {
				lines[i] = m.Clip(lines[i], cw)
			}
		}
	}

	// Step 7 (Horizontal centering): CenterXWith per line.
	offsets := make([]style.TTYX, len(lines))
	for i, line := range lines {
		offsets[i] = bridge.CenterX(len([]rune(line)), ctx.Metrics(tiercatalog.TierNormal))
	}

	// Step 8 (Vertical centering): center the block of lines.
	blockHeight := len(lines) * rowHeight
	offsetY := layout.TTYY((bridge.AvailableContentHeight() - blockHeight) / 2)
	if offsetY < 0 {
		offsetY = 0
	}

	// Step 9 (Emit): build tiers slice (all TierNormal).
	tiers := make([]tiercatalog.Tier, len(lines))
	for i := range tiers {
		tiers[i] = tiercatalog.TierNormal
	}

	return style.ViewData{
		PaddingPct: 2,
		Items:       lines,
		Tiers:       tiers,
		LineOffsets: offsets,
		OffsetY:     offsetY,
		
		Sprites:     sprites,
	}
}
