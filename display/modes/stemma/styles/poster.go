package styles

import (
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// posterBuild is the poster engine: a large header over the device rows in a
// small font, centered on the panel as one block. When the block is too tall,
// rows are dropped from the bottom; when a row is too wide, it takes a smaller
// font tier. The poster's frame, when it has one, is the style's Params.Decor.
func posterBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 2})
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}

	largeEntry := ctx.Entry(tiercatalog.TierLarge)
	smallEntry := ctx.Entry(tiercatalog.TierSmall)
	type rowSpec struct {
		text  string
		tier  tiercatalog.Tier
		entry tiercatalog.Entry
	}
	var header []rowSpec
	var secondary []rowSpec
	if len(snap.Rows) == 0 {
		header = []rowSpec{{text: source.NoDevicesText, tier: tiercatalog.TierLarge, entry: largeEntry}}
	} else {
		headerText := p.HeaderText
		if headerText == "" {
			headerText = "STEMMA QT"
		}
		header = []rowSpec{{text: headerText, tier: tiercatalog.TierLarge, entry: largeEntry}}
		for _, r := range snap.Rows {
			secondary = append(secondary, rowSpec{text: r.Mark + " " + r.Candidates[0], tier: tiercatalog.TierSmall, entry: smallEntry})
		}
	}

	groupGap := largeEntry.RowHeight / 2
	if groupGap < 8 {
		groupGap = 8
	}
	allRows := append(header, secondary...)
	includeSecondary := len(secondary) > 0
	totalHeight := 0
	for _, r := range header {
		totalHeight += r.entry.RowHeight
	}
	for _, r := range secondary {
		totalHeight += r.entry.RowHeight
	}
	if includeSecondary {
		totalHeight += groupGap
	}

	visibleRows := allRows
	if totalHeight > bridge.AvailableContentHeight() {
		includeSecondary = false
		visibleRows = header
		for i := len(secondary); i > 0; i-- {
			candidate := append(header, secondary[:i]...)
			h := 0
			for _, r := range candidate {
				h += r.entry.RowHeight
			}
			h += groupGap
			if h <= bridge.AvailableContentHeight() {
				visibleRows = candidate
				includeSecondary = true
				break
			}
		}
	}

	// Size each row DOWN until its whole text fits; never truncate (see
	// StyleContext.FitTierOrSmallest). Heights only shrink, so the vertical fit
	// above stays valid.
	for i := range visibleRows {
		tier := ctx.FitTierOrSmallest(visibleRows[i].text, bridge.AvailableContentWidth(), visibleRows[i].tier)
		visibleRows[i].tier = tier
		visibleRows[i].entry = ctx.Entry(tier)
	}

	offsets := make([]style.TTYX, len(visibleRows))
	for i, r := range visibleRows {
		offsets[i] = bridge.CenterX(len([]rune(r.text)), layout.NewMetrics(r.entry.GlyphAdvance, r.entry.GlyphWidth, r.entry.RowHeight, r.entry.FontID))
	}

	var blockHeight int
	for _, r := range visibleRows {
		blockHeight += r.entry.RowHeight
	}
	if includeSecondary && len(visibleRows) > len(header) {
		blockHeight += groupGap
	}
	offsetY := layout.TTYY((bridge.AvailableContentHeight() - blockHeight) / 2)
	if offsetY < 0 {
		offsetY = 0
	}

	items := make([]string, len(visibleRows))
	tiers := make([]tiercatalog.Tier, len(visibleRows))
	for i, r := range visibleRows {
		items[i] = r.text
		tiers[i] = r.tier
	}
	return style.ViewData{Items: items, Tiers: tiers, LineOffsets: offsets, OffsetY: offsetY, PaddingPct: 2}
}
