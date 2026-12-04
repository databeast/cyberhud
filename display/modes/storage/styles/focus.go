package styles

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
	"github.com/databeast/cyberhud/runtime/host"
)

// Focus view geometry.
const (
	// focusPaddingPct is the panel inset, passed to both ctx.Layout and
	// ViewData.PaddingPct.
	focusPaddingPct = 4
	// minGraphChars is the narrowest rate history or usage bar worth drawing,
	// in glyph advances.
	minGraphChars = 4
	// rateGraphFloor is the smallest full-scale value of the rate history, so
	// an idle disk's few bytes per second do not fill the graph.
	rateGraphFloor = 64 * 1024
	// noRate is shown in place of a rate until two counter readings exist.
	noRate = "--"
)

// focusRow is one kind of row the focus view can show.
type focusRow int

const (
	rowName       focusRow = iota // the mount's name
	rowRead                       // "R <rate>", with its history beside it when inline
	rowWrite                      // "W <rate>", with its history beside it when inline
	rowUsage                      // the usage percentage, with its bar beside it when inline
	rowFree                       // "<free> free"
	rowTotal                      // "<total> total"
	rowReadGraph                  // the read history alone, under rowRead when stacked
	rowWriteGraph                 // the write history alone, under rowWrite when stacked
	rowUsageBar                   // the usage bar alone, under rowUsage when stacked
)

// Content sets, richest first. Each smaller one drops what matters least:
// the space lines, then the name, then the rates.
var (
	focusFull       = []focusRow{rowName, rowRead, rowWrite, rowUsage, rowFree, rowTotal}
	focusNoSpace    = []focusRow{rowName, rowRead, rowWrite, rowUsage}
	focusRatesUsage = []focusRow{rowRead, rowWrite, rowUsage}
	focusUsageOnly  = []focusRow{rowUsage}
)

// focusAttempt is one content set tried within one range of font sizes.
type focusAttempt struct {
	rows  []focusRow
	small bool // try the fonts below barsFloorTier instead of those at or above it
}

// focusAttempts is the search order. The rates are the point of the view, so
// the name and space lines are dropped before the font shrinks below
// barsFloorTier, and the font shrinks before the rates are dropped.
var focusAttempts = []focusAttempt{
	{focusFull, false},
	{focusNoSpace, false},
	{focusRatesUsage, false},
	{focusRatesUsage, true},
	{focusUsageOnly, false},
	{focusUsageOnly, true},
}

// focusPlan is a solved focus view: which rows, at which font, and the row
// solution that places them.
type focusPlan struct {
	rows    []focusRow
	stacked bool
	tier    tiercatalog.Tier
	rank    int // position of tier in the candidate list; lower is larger
	m       layout.Metrics
	result  layout.RowsResult
	// valueChars is the width of the text on rows that carry a graph: the
	// rate rows, and the usage row right-aligned beneath them.
	valueChars int
}

// buildFocusStyle renders one filesystem, the one the user picked with
// focus_mount: its read and write rates with a minute of history, then its
// usage percentage and bar, and its free and total space. Every row uses the
// largest font that fits the panel, with each graph beside its value where
// the width allows and on its own line below where it does not. On smaller
// panels the space lines, then the name, then the rates are dropped.
func buildFocusStyle(snapshot source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, _ def) style.ViewData {
	m, ok := snapshot.Focus(pol.FocusMount)
	if !ok {
		return style.ViewData{Items: []string{"no storage"}}
	}
	unit := textfmt.ByteUnit(pol.Unit)
	bridge := ctx.Layout(focusPaddingPct)
	pl, ok := solveFocus(ctx, bridge, m, unit)
	if !ok {
		return placeBarOnly(ctx, bridge, m)
	}
	return placeFocus(ctx, bridge, pl, m, unit)
}

// solveFocus walks focusAttempts and returns the first that fits. Within an
// attempt it takes whichever arrangement fits the larger font, preferring
// graphs beside their values on a tie.
func solveFocus(ctx style.StyleContext, bridge layout.LayoutCalculator, m source.MountUsage, unit textfmt.ByteUnit) (focusPlan, bool) {
	tiers := tiersDown(ctx, barsMaxTier)
	floor := len(tiers)
	for i, t := range tiers {
		if tierBelow(ctx, t, barsFloorTier) {
			floor = i
			break
		}
	}
	for _, a := range focusAttempts {
		pass := tiers[:floor]
		if a.small {
			pass = tiers[floor:]
		}
		inline, okI := fitFocus(ctx, bridge, m, unit, a.rows, false, pass)
		stacked, okS := fitFocus(ctx, bridge, m, unit, a.rows, true, pass)
		switch {
		case okI && (!okS || inline.rank <= stacked.rank):
			return inline, true
		case okS:
			return stacked, true
		}
	}
	return focusPlan{}, false
}

// fitFocus returns the first tier, largest first, at which these rows fit in
// the given arrangement: the widest row (counting a minimum graph beside an
// inline graph row) fits the width, and every row fits the height.
func fitFocus(ctx style.StyleContext, bridge layout.LayoutCalculator, m source.MountUsage, unit textfmt.ByteUnit, content []focusRow, stacked bool, tiers []tiercatalog.Tier) (focusPlan, bool) {
	pl := focusPlan{rows: content, stacked: stacked, valueChars: pctChars}
	if hasRow(content, rowRead) {
		pl.valueChars = 2 + rateChars(unit)
	}
	widest := pl.valueChars + barGutterChars + minGraphChars
	if stacked {
		pl.rows = stackGraphs(content)
		widest = pl.valueChars
		if minGraphChars > widest {
			widest = minGraphChars
		}
	}
	if hasRow(content, rowName) && len(mountName(m)) > widest {
		widest = len(mountName(m))
	}
	if hasRow(content, rowFree) && byteChars(unit)+len(" total") > widest {
		widest = byteChars(unit) + len(" total")
	}
	probe := strings.Repeat("M", widest)
	for rank, tier := range tiers {
		fm := ctx.Metrics(tier)
		if !fm.Usable() || !fm.Fits(probe, bridge.AvailableContentWidth()) {
			continue
		}
		inputs := make([]layout.RowInput, len(pl.rows))
		for i := range inputs {
			inputs[i] = layout.RowInput{TextLen: widest, Font: fm}
		}
		res := bridge.LayoutRows(inputs)
		if res.VisibleCount < len(pl.rows) {
			continue
		}
		pl.tier, pl.rank, pl.m, pl.result = tier, rank, fm, res
		return pl, true
	}
	return focusPlan{}, false
}

// stackGraphs returns content with each graph row followed by a row that
// holds its graph alone.
func stackGraphs(content []focusRow) []focusRow {
	out := make([]focusRow, 0, 2*len(content))
	for _, r := range content {
		out = append(out, r)
		switch r {
		case rowRead:
			out = append(out, rowReadGraph)
		case rowWrite:
			out = append(out, rowWriteGraph)
		case rowUsage:
			out = append(out, rowUsageBar)
		}
	}
	return out
}

// placeFocus lays a solved plan out, text left-aligned at the content edge.
// Inline, the graphs share one column from the end of the value text to the
// right content edge; stacked, each graph spans the content width on its own
// row.
func placeFocus(ctx style.StyleContext, bridge layout.LayoutCalculator, pl focusPlan, m source.MountUsage, unit textfmt.ByteUnit) style.ViewData {
	isColor := isColorPanel(ctx)
	fill := m.Percent()
	usageCol := usageColor(fill, isColor)
	bands := rowBandsFor(bridge, pl.result, len(pl.rows), pl.m.RowHeight())

	ox, _ := bridge.ContentOrigin()
	graphX0 := ox + pl.m.TextWidth(strings.Repeat("M", pl.valueChars)) + barGutterChars*pl.m.Advance()
	if pl.stacked {
		graphX0 = ox
	}
	graphX1 := ox + bridge.AvailableContentWidth()
	graphH := ctx.Entry(pl.tier).GlyphHeight
	if graphH <= 0 || graphH > pl.m.RowHeight() {
		graphH = pl.m.RowHeight()
	}
	graphRect := func(i int) image.Rectangle {
		y := bands[i].Min.Y + (bands[i].Dy()-graphH)/2
		return image.Rect(graphX0, y, graphX1, y+graphH)
	}
	scale := rateScale(m)
	readGraph := func(i int) *widgets.Sprite { return rateGraph(graphRect(i), m.ReadHistory, scale, isColor) }
	writeGraph := func(i int) *widgets.Sprite { return rateGraph(graphRect(i), m.WriteHistory, scale, isColor) }
	usageGraph := func(i int) *widgets.Sprite { return usageBar(graphRect(i), fill, usageCol, isColor) }

	n := len(pl.rows)
	vd := style.ViewData{
		Items:        make([]string, n),
		Colors:       make([]color.Color, n),
		Tiers:        make([]tiercatalog.Tier, n),
		LineOffsets:  make([]style.TTYX, n),
		OffsetY:      pl.result.OffsetY,
		RowHeights:   pl.result.RowHeights,
		Spacing:      pl.result.Spacing,
		VisibleCount: pl.result.VisibleCount,
		PaddingPct:   focusPaddingPct,
	}
	for i, row := range pl.rows {
		vd.Tiers[i] = pl.tier
		vd.Colors[i] = usagePlain
		var graph *widgets.Sprite
		switch row {
		case rowName:
			vd.Items[i] = mountName(m)
		case rowRead:
			vd.Items[i] = fmt.Sprintf("R %*s", pl.valueChars-2, rateText(m.Read, m.RatesKnown, unit))
			if !pl.stacked {
				graph = readGraph(i)
			}
		case rowWrite:
			vd.Items[i] = fmt.Sprintf("W %*s", pl.valueChars-2, rateText(m.Write, m.RatesKnown, unit))
			if !pl.stacked {
				graph = writeGraph(i)
			}
		case rowUsage:
			vd.Items[i] = fmt.Sprintf("%*s", pl.valueChars, pctText(fill))
			vd.Colors[i] = usageCol
			if !pl.stacked {
				graph = usageGraph(i)
			}
		case rowFree:
			vd.Items[i] = textfmt.Bytes(m.FreeBytes, unit) + " free"
		case rowTotal:
			vd.Items[i] = textfmt.Bytes(m.TotalBytes, unit) + " total"
		case rowReadGraph:
			graph = readGraph(i)
		case rowWriteGraph:
			graph = writeGraph(i)
		case rowUsageBar:
			graph = usageGraph(i)
		}
		if graph != nil {
			graph.Label = fmt.Sprintf("storage-focus-graph-%d", i)
			vd.Sprites = append(vd.Sprites, *graph)
		}
	}
	return vd
}

// rateGraph renders a rate history as a filled line in bounds, scaled so
// scale is full height. Nil when bounds is empty.
func rateGraph(bounds image.Rectangle, history []host.BytesPerSecond, scale float64, isColor bool) *widgets.Sprite {
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil
	}
	data := make([]float64, len(history))
	for i, v := range history {
		data[i] = float64(v) / scale
	}
	return sparkline.Render(sparkline.Config{
		Data:       data,
		Style:      sparkline.Line,
		Bounds:     bounds,
		Foreground: usagePlain,
		Background: barBackground(isColor),
	})
}

// rateScale is the full-scale value shared by the read and write histories,
// so the two graphs compare directly: their highest sample, but at least
// rateGraphFloor.
func rateScale(m source.MountUsage) float64 {
	top := float64(rateGraphFloor)
	for _, h := range [][]host.BytesPerSecond{m.ReadHistory, m.WriteHistory} {
		for _, v := range h {
			if float64(v) > top {
				top = float64(v)
			}
		}
	}
	return top
}

// rateText formats a transfer rate ("16M/s"), or noRate when it is not
// known yet.
func rateText(v host.BytesPerSecond, known bool, unit textfmt.ByteUnit) string {
	if !known {
		return noRate
	}
	if v < 0 {
		v = 0
	}
	return textfmt.Bytes(uint64(v), unit) + "/s"
}

// byteChars is the widest string textfmt.Bytes produces in unit, so a value
// column never resizes as the numbers change.
func byteChars(unit textfmt.ByteUnit) int {
	w := 0
	for _, v := range []uint64{1023, 1023 << 10, 1023 << 20, 1023 << 30, 1023 << 40, 999_000_000_000} {
		if n := len(textfmt.Bytes(v, unit)); n > w {
			w = n
		}
	}
	return w
}

// rateChars is the widest rate text in unit.
func rateChars(unit textfmt.ByteUnit) int { return byteChars(unit) + len("/s") }

func hasRow(rows []focusRow, r focusRow) bool {
	for _, x := range rows {
		if x == r {
			return true
		}
	}
	return false
}
