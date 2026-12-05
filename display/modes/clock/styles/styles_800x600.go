package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

// Clock style declarations for the 800x480 / large panels.
//
// Most entries are declarations over the core layouts in core.go. The
// MonoSlow800x480Style mono-slow poster keeps a fully bespoke BuildFn showcasing
// per-display hand-tuning: TierHuge header with TierSmall secondary rows.

var GrayscaleSlow800x480Style = styleDef{
	name: "grayscale-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
}

// GrayscaleFast800x480Style is the grayscale fallback for the 800×480 color TFT panel.
var GrayscaleFast800x480Style = styleDef{
	name: "grayscale-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{Fast: true},
}

var ColorSlow800x480Style = styleDef{
	name: "color-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
}

// ColorLarge800x480Style targets the 800×480 color TFT panel.
var ColorLarge800x480Style = styleDef{
	name: "color-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
}

// MonoSlow800x480Style targets the 800×480 landscape monochrome slow-refresh
// slow panel. Its bespoke poster layout uses TierHuge for the time header and
// TierSmall for date/weekday secondary rows, with the full 9-step polish
// pipeline: guard → border default → tier resolution → row assembly → adaptive
// fitting → truncation → centering → emit.
var MonoSlow800x480Style = styleDef{
	name: "mono-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: monoSlowPoster800x480, Decor: border.On("sharp")},
}

func monoSlowPoster800x480(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	hints := ctx.Hints()

	// Step 1 (Guard): early return for zero/negative content dimensions.
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 2})
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}

	// Step 2 (Border): the poster's frame is this style's border default
	// (Params.Decor); the framework draws it.
	var sprites []widgets.Sprite

	// Step 3 (Tier resolution): TierHuge for header, TierSmall for secondary.
	hugeEntry := ctx.Entry(tiercatalog.TierHuge)
	smallEntry := ctx.Entry(tiercatalog.TierSmall)

	// Step 4 (Row assembly): header = time at TierHuge, secondary = date/weekday at TierSmall.
	type rowSpec struct {
		text  string
		tier  tiercatalog.Tier
		entry tiercatalog.Entry
	}

	header := []rowSpec{
		{text: data.Time, tier: tiercatalog.TierHuge, entry: hugeEntry},
	}

	var secondary []rowSpec
	if data.Date != "" {
		secondary = append(secondary, rowSpec{text: data.Date, tier: tiercatalog.TierSmall, entry: smallEntry})
	}
	if data.Weekday != "" {
		secondary = append(secondary, rowSpec{text: data.Weekday, tier: tiercatalog.TierSmall, entry: smallEntry})
	}

	// Step 5 (GroupGap): half of TierHuge row height, minimum 8px.
	groupGap := hugeEntry.RowHeight / 2
	if groupGap < 8 {
		groupGap = 8
	}

	// Step 6 (Adaptive fitting): drop secondary rows from end until fit.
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

	// Step 7 (Fit): size each row DOWN from its tier until its whole text fits the
	// width; never truncate (a clipped time reads as no time, and Truncate's
	// ellipsis renders as tofu). Heights only shrink, so the vertical fit decided
	// above stays valid and the centering below reads the updated entry.
	for i := range visibleRows {
		tier := ctx.FitTierOrSmallest(visibleRows[i].text, bridge.AvailableContentWidth(), visibleRows[i].tier)
		visibleRows[i].tier = tier
		visibleRows[i].entry = ctx.Entry(tier)
	}

	// Step 8 (Centering): horizontal per-tier, vertical center.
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

	// Step 9 (Emit): ViewData with Items, Tiers, LineOffsets, OffsetY, Sprites.
	items := make([]string, len(visibleRows))
	tiers := make([]tiercatalog.Tier, len(visibleRows))
	for i, r := range visibleRows {
		items[i] = r.text
		tiers[i] = r.tier
	}

	return style.ViewData{
		PaddingPct: 2,
		Items:       items,
		Tiers:       tiers,
		LineOffsets: offsets,
		OffsetY:     offsetY,
		
		Sprites:     sprites,
	}
}

// ColorFast800x480OdometerStyle is the 800x480 clock on odometer wheels.
var ColorFast800x480OdometerStyle = styleDef{
	name: "color-fast-800x480-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{Fast: true, Color: true, Cadence: OdometerCadence, BuildFn: buildColorFast800x480Odometer},
}

func buildColorFast800x480Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}

// GrayscaleFast800x480OdometerStyle is the 800x480 clock on odometer wheels.
var GrayscaleFast800x480OdometerStyle = styleDef{
	name: "grayscale-fast-800x480-odometer",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{Fast: true, Cadence: OdometerCadence, BuildFn: buildGrayscaleFast800x480Odometer},
}

func buildGrayscaleFast800x480Odometer(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	return odometerBuild(data, pol, ctx, d)
}
