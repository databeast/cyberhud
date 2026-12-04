package styles

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
)

// Bars overview geometry.
const (
	// barsPaddingPct is the panel inset, passed to both ctx.Layout and
	// ViewData.PaddingPct.
	barsPaddingPct = 4
	// barsMaxTier is the largest font the overview grows to.
	barsMaxTier = tiercatalog.TierColossal
	// barsFloorTier is the smallest font used while every mount still fits;
	// below it, the least-urgent mounts are dropped before the text shrinks
	// further.
	barsFloorTier = tiercatalog.TierNormal
	// pctChars is the width of the right-aligned percentage column ("100%").
	pctChars = 4
	// barGutterChars is the gap between a row's text and its bar, in glyph
	// advances.
	barGutterChars = 1
	// minBarChars is the narrowest bar worth drawing, in glyph advances. A
	// tier that leaves less room than this beside the text is too large.
	minBarChars = 4
)

// barsForm is how one mount's row is arranged.
type barsForm int

const (
	// formInline puts "<name> NN%" and the bar on one line.
	formInline barsForm = iota
	// formStacked puts the name on one line and "NN%" plus the bar on the line
	// below, for panels too narrow for the inline form.
	formStacked
)

// barsPlan is a solved overview: which mounts are shown, in which form, at
// which font, and the row solution that places them.
type barsPlan struct {
	mounts []source.MountUsage
	form   barsForm
	tier   tiercatalog.Tier
	rank   int // position of tier in the candidate list; lower is larger
	m      layout.Metrics
	nameW  int // widest mount name, in characters
	result layout.RowsResult
}

// rowsPerMount is how many text rows each mount takes in this form.
func (p barsPlan) rowsPerMount() int {
	if p.form == formStacked {
		return 2
	}
	return 1
}

// barTextChars is the character width of the text on a mount's bar row: the
// name column, a space and the percentage column inline; the percentage
// column alone when stacked.
func (p barsPlan) barTextChars() int {
	if p.form == formStacked {
		return pctChars
	}
	return p.nameW + 1 + pctChars
}

// blockChars is the widest row the form needs room for, counting the
// minimum bar beside the text.
func (p barsPlan) blockChars() int {
	w := p.barTextChars() + barGutterChars + minBarChars
	if p.form == formStacked && p.nameW > w {
		return p.nameW
	}
	return w
}

// buildBarsStyle renders the multi-mount overview: each filesystem as its
// name, "NN%", and a usage bar in a column that every mount shares. The view
// grows to the largest font that fits the panel both ways, on one line per
// mount where the width allows and two lines per mount where it does not.
// Mounts arrive root first, then most-used first, so when not every mount
// fits, the least-urgent ones are dropped.
func buildBarsStyle(snapshot source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, _ def) style.ViewData {
	if len(snapshot.Mounts) == 0 {
		return style.ViewData{Items: []string{"no storage data"}}
	}
	bridge := ctx.Layout(barsPaddingPct)
	pl, ok := solveBars(ctx, bridge, snapshot.Mounts)
	if !ok {
		return placeBarOnly(ctx, bridge, snapshot.Mounts[0])
	}
	return placeBars(ctx, bridge, pl)
}

// solveBars finds the richest overview that fits: every mount at the largest
// font down to barsFloorTier, then fewer mounts, then smaller fonts. For each
// mount count it takes whichever form fits the larger font, preferring the
// inline form on a tie.
func solveBars(ctx style.StyleContext, bridge layout.LayoutCalculator, mounts []source.MountUsage) (barsPlan, bool) {
	tiers := tiersDown(ctx, barsMaxTier)
	floor := len(tiers)
	for i, t := range tiers {
		if tierBelow(ctx, t, barsFloorTier) {
			floor = i
			break
		}
	}
	for _, pass := range [][]tiercatalog.Tier{tiers[:floor], tiers[floor:]} {
		for n := len(mounts); n >= 1; n-- {
			inline, okI := fitBars(ctx, bridge, mounts[:n], formInline, pass)
			stacked, okS := fitBars(ctx, bridge, mounts[:n], formStacked, pass)
			switch {
			case okI && (!okS || inline.rank <= stacked.rank):
				return inline, true
			case okS:
				return stacked, true
			}
		}
	}
	return barsPlan{}, false
}

// fitBars returns the first tier, largest first, at which these mounts fit in
// the given form: the widest row plus a minimum bar fits the width, and every
// row fits the height.
func fitBars(ctx style.StyleContext, bridge layout.LayoutCalculator, mounts []source.MountUsage, form barsForm, tiers []tiercatalog.Tier) (barsPlan, bool) {
	pl := barsPlan{mounts: mounts, form: form, nameW: widestName(mounts)}
	nRows := len(mounts) * pl.rowsPerMount()
	for rank, tier := range tiers {
		m := ctx.Metrics(tier)
		if !m.Usable() {
			continue
		}
		if m.TextWidth(strings.Repeat("M", pl.blockChars())) > bridge.AvailableContentWidth() {
			continue
		}
		inputs := make([]layout.RowInput, nRows)
		for i := range inputs {
			inputs[i] = layout.RowInput{TextLen: pl.blockChars(), Font: m}
		}
		res := bridge.LayoutRows(inputs)
		if res.VisibleCount < nRows {
			continue
		}
		pl.tier, pl.rank, pl.m, pl.result = tier, rank, m, res
		return pl, true
	}
	return barsPlan{}, false
}

// placeBars lays a solved plan out: text left-aligned at the content edge,
// the shared bar column from the end of the bar row's text to the right
// content edge.
func placeBars(ctx style.StyleContext, bridge layout.LayoutCalculator, pl barsPlan) style.ViewData {
	nRows := len(pl.mounts) * pl.rowsPerMount()
	isColor := isColorPanel(ctx)
	bands := rowBandsFor(bridge, pl.result, nRows, pl.m.RowHeight())

	ox, _ := bridge.ContentOrigin()
	barX0 := ox + pl.m.TextWidth(strings.Repeat("M", pl.barTextChars())) + barGutterChars*pl.m.Advance()
	barX1 := ox + bridge.AvailableContentWidth()
	barH := ctx.Entry(pl.tier).GlyphHeight
	if barH <= 0 || barH > pl.m.RowHeight() {
		barH = pl.m.RowHeight()
	}

	vd := style.ViewData{
		Items:        make([]string, 0, nRows),
		Colors:       make([]color.Color, 0, nRows),
		Tiers:        make([]tiercatalog.Tier, 0, nRows),
		LineOffsets:  make([]style.TTYX, 0, nRows),
		OffsetY:      pl.result.OffsetY,
		RowHeights:   pl.result.RowHeights,
		Spacing:      pl.result.Spacing,
		VisibleCount: pl.result.VisibleCount,
		PaddingPct:   barsPaddingPct,
	}
	addRow := func(text string, col color.Color) {
		vd.Items = append(vd.Items, text)
		vd.Colors = append(vd.Colors, col)
		vd.Tiers = append(vd.Tiers, pl.tier)
		vd.LineOffsets = append(vd.LineOffsets, 0)
	}
	for i, m := range pl.mounts {
		fill := m.Percent()
		col := usageColor(fill, isColor)
		if pl.form == formStacked {
			addRow(mountName(m), col)
			addRow(fmt.Sprintf("%*s", pctChars, pctText(fill)), col)
		} else {
			addRow(fmt.Sprintf("%-*s %*s", pl.nameW, mountName(m), pctChars, pctText(fill)), col)
		}

		band := bands[len(vd.Items)-1] // the row holding the percentage
		y := band.Min.Y + (band.Dy()-barH)/2
		if bar := usageBar(image.Rect(barX0, y, barX1, y+barH), fill, col, isColor); bar != nil {
			bar.Label = fmt.Sprintf("storage-bar-%d", i)
			vd.Sprites = append(vd.Sprites, *bar)
		}
	}
	return vd
}

// placeBarOnly is the overview on a panel too small for any text: the first
// mount's usage bar across the whole content area.
func placeBarOnly(ctx style.StyleContext, bridge layout.LayoutCalculator, m source.MountUsage) style.ViewData {
	isColor := isColorPanel(ctx)
	ox, oy := bridge.ContentOrigin()
	area := image.Rect(ox, oy, ox+bridge.AvailableContentWidth(), oy+bridge.AvailableContentHeight())
	vd := style.ViewData{PaddingPct: barsPaddingPct}
	if bar := usageBar(area, m.Percent(), usageColor(m.Percent(), isColor), isColor); bar != nil {
		bar.Label = "storage-bar-0"
		vd.Sprites = append(vd.Sprites, *bar)
	}
	style.GuardEmptyItems(&vd)
	return vd
}

// rowBandsFor returns the world rectangle each of nRows solved rows is drawn
// in, stepping from the block origin by RowHeights[i] + Spacing, exactly as
// the renderer places the rows. fallbackRH covers rows missing a height.
func rowBandsFor(bridge layout.LayoutCalculator, res layout.RowsResult, nRows, fallbackRH int) []image.Rectangle {
	origin := bridge.TTYToPixel(0, res.OffsetY)
	bands := make([]image.Rectangle, nRows)
	y := origin.Y
	for i := range bands {
		rh := fallbackRH
		if i < len(res.RowHeights) {
			rh = res.RowHeights[i]
		}
		bands[i] = image.Rect(origin.X, y, origin.X+bridge.AvailableContentWidth(), y+rh)
		y += rh + res.Spacing
	}
	return bands
}

// usageBar renders a linear usage bar into bounds, or nil if bounds is empty.
func usageBar(bounds image.Rectangle, fill float64, fg color.RGBA, isColor bool) *widgets.Sprite {
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return nil
	}
	return progressbar.Render(progressbar.Config{
		Style:      progressbar.Linear,
		Value:      fill,
		Bounds:     bounds,
		Foreground: fg,
		Background: barBackground(isColor),
	})
}

// pctText formats a usage fraction as a whole percentage ("93%").
func pctText(fill float64) string { return fmt.Sprintf("%d%%", int(fill*100+0.5)) }

// widestName returns the longest mount name among mounts, in characters.
func widestName(mounts []source.MountUsage) int {
	w := 0
	for _, m := range mounts {
		if n := len(mountName(m)); n > w {
			w = n
		}
	}
	return w
}

// mountName is how a filesystem is named on screen: its volume label when it
// has one, otherwise its absolute mountpoint.
func mountName(m source.MountUsage) string {
	if m.Label != "" {
		return m.Label
	}
	return m.Mountpoint
}

// tierBelow reports whether tier a is a smaller font size than tier b, by
// their order in the font catalog.
func tierBelow(ctx style.StyleContext, a, b tiercatalog.Tier) bool {
	order := ctx.FontCatalog().Tiers()
	rank := func(t tiercatalog.Tier) int {
		for i, x := range order {
			if x == tiercatalog.NormalizeTier(t) {
				return i
			}
		}
		return -1
	}
	return rank(a) < rank(b)
}

// tiersDown returns the catalog's tiers from ceiling down to the smallest,
// skipping tiers that resolve to the same font as a larger one.
func tiersDown(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	all := ctx.FontCatalog().Tiers()
	ceil := tiercatalog.NormalizeTier(ceiling)
	var out []tiercatalog.Tier
	seen := map[string]bool{}
	started := false
	for i := len(all) - 1; i >= 0; i-- {
		t := tiercatalog.NormalizeTier(all[i])
		if t == ceil {
			started = true
		}
		if !started {
			continue
		}
		id := ctx.Entry(t).FontID
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, t)
	}
	return out
}
