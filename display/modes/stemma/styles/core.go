package styles

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

type layoutKind uint8

const (
	layoutSummary layoutKind = iota
	layoutList
	layoutPoster
)

// Params holds the hand-tweakable knobs for a STEMMA style declaration.
// Layout selects a shared STEMMA layout; BuildFn swaps in a bespoke layout for a
// single style when a mode needs something unique.
type Params struct {
	RowFormatter func(*source.Device, int) string
	BuildFn      func(data source.StemmaSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData
	HeaderText   string
	Layout       layoutKind

	// Decor is this style's decoration defaults (border frame, wallpaper),
	// layered over the mode's. Nil leaves the mode's defaults in charge.
	Decor decorations.Defaults
}

type def struct {
	name string
	reqs style.SurfaceRequirements
	p    Params
}

var _ style.Style[source.StemmaSnapshot, source.Policy] = def{}

func (d def) Name() string { return d.name }

// DecorationDefaults implements style.DecorationDefaulter.
func (d def) DecorationDefaults() decorations.Defaults { return d.p.Decor }

func (d def) Requirements() style.SurfaceRequirements { return d.reqs }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.reqs, hints)
}

func (d def) Build(data source.StemmaSnapshot, pol source.Policy, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(data, pol, ctx, d)
	}
	switch d.p.Layout {
	case layoutSummary:
		return summaryBuild(data)
	case layoutPoster:
		return posterBuild(data, ctx, d.p)
	default:
		return listBuild(data, ctx, d.p)
	}
}

func summaryBuild(snapshot source.StemmaSnapshot) style.ViewData {
	if len(snapshot.Devices) == 0 {
		return style.ViewData{Items: []string{"(no devices found)"}}
	}
	presentCount := 0
	for _, d := range snapshot.Devices {
		if d.Present {
			presentCount++
		}
	}
	return style.ViewData{Items: []string{summaryLine(presentCount, len(snapshot.Devices))}}
}

func listBuild(snapshot source.StemmaSnapshot, ctx style.StyleContext, p Params) style.ViewData {
	if len(snapshot.Devices) == 0 {
		return style.ViewData{Items: []string{"(no devices found)"}}
	}

	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 0})
	m := ctx.DefaultMetrics()
	maxRows := bridge.MaxVisibleRows(m)

	// The status icon occupies the first iconCells columns of every row, so the
	// row text must fit in what is left: content width minus the icon's footprint,
	// measured in exact pixels.
	iconCells := iconWidthInGlyphs(m.Advance())
	cw := bridge.AvailableContentWidth() - iconCells*m.Advance()
	if cw < 0 {
		cw = 0
	}

	visibleDevs := snapshot.Devices
	if maxRows > 0 && len(visibleDevs) > maxRows {
		visibleDevs = visibleDevs[:maxRows]
	}

	// Rows share one font (the icon sprites are cell-aligned to it), so a row too
	// wide for the panel sheds low-value fields (bus, then address) rather than
	// being truncated; only a name too long even alone is hard-clipped, with no
	// ellipsis. Widths are exact (Metrics.TextWidth), not a character-count guess.
	// nameWidth is only a hint for custom RowFormatters (their signature takes a
	// column budget); the default formatter ignores it and fitting below is exact.
	nameWidth := 0
	if m.Advance() > 0 {
		nameWidth = cw / m.Advance()
	}
	items := make([]string, len(visibleDevs))
	for i, d := range visibleDevs {
		cands := deviceRowCandidates(d, nameWidth, p.RowFormatter)
		row := cands[len(cands)-1]
		for _, c := range cands {
			if m.Fits(c, cw) {
				row = c
				break
			}
		}
		items[i] = m.Clip(row, cw)
	}

	vd := style.ViewData{Items: items, Colors: BuildColors(visibleDevs, ColorPresent, ColorAbsent)}
	if snapshot.GetIcon != nil {
		suppCtx := widgets.SuppressionContext{
			IsEink:          false,
			AvailableWidth:  bridge.AvailableContentWidth(),
			AvailableHeight: bridge.AvailableContentHeight(),
		}
		comp := widgets.NewCompositor(suppCtx)
		for i, dev := range visibleDevs {
			comp.Add(&deviceIconRenderable{dev: dev, getIcon: snapshot.GetIcon, pos: bridge.CellToPixel(i, 0, m)})
		}
		vd.Sprites = comp.Sprites()
	}
	return vd
}

func posterBuild(snapshot source.StemmaSnapshot, ctx style.StyleContext, p Params) style.ViewData {
	hints := ctx.Hints()
	bridge := layout.NewLayoutBridge(hints, layout.BridgeConfig{PaddingPct: 2})
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		return style.ViewData{Items: []string{"(too small)"}}
	}

	// The poster's frame, when it has one, is the style's Params.Decor default.
	var sprites []widgets.Sprite

	largeEntry := ctx.Entry(tiercatalog.TierLarge)
	smallEntry := ctx.Entry(tiercatalog.TierSmall)
	type rowSpec struct {
		text  string
		tier  tiercatalog.Tier
		entry tiercatalog.Entry
	}
	var header []rowSpec
	var secondary []rowSpec
	if len(snapshot.Devices) == 0 {
		header = []rowSpec{{text: "(no devices found)", tier: tiercatalog.TierLarge, entry: largeEntry}}
	} else {
		headerText := p.HeaderText
		if headerText == "" {
			headerText = "STEMMA QT"
		}
		header = []rowSpec{{text: headerText, tier: tiercatalog.TierLarge, entry: largeEntry}}
		for _, dev := range snapshot.Devices {
			secondary = append(secondary, rowSpec{text: formatDeviceRow(dev, 24, p.RowFormatter), tier: tiercatalog.TierSmall, entry: smallEntry})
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
	return style.ViewData{Items: items, Tiers: tiers, LineOffsets: offsets, OffsetY: offsetY, Sprites: sprites, PaddingPct: 2}
}
