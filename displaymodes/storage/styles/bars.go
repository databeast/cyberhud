package styles

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/iconset"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/runtime/host"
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
	mounts []source.MountView
	form   barsForm
	tier   tiercatalog.Tier
	rank   int // position of tier in the candidate list; lower is larger
	m      layout.Metrics
	nameW  int // widest mount name, in characters
	result layout.RowsResult
	icon   *iconPlan // the device icon column; nil when the rows carry none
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
func buildBarsStyle(v source.View, ctx style.StyleContext, _ def) style.ViewData {
	if len(v.Mounts) == 0 {
		return modekit.Message(ctx, "no storage data")
	}
	bridge := ctx.Layout(barsPaddingPct)
	pl, ok := solveBars(ctx, bridge, v.Mounts, iconset.New(ctx, "storage device icons"))
	if !ok {
		return placeBarOnly(ctx, bridge, v.Mounts[0])
	}
	return placeBars(ctx, bridge, pl)
}

// solveBars finds the richest overview that fits: every mount with a device
// icon each at the largest font down to barsFloorTier, else every mount
// without icons, then fewer mounts, then smaller fonts. For each mount count
// it takes whichever form fits the larger font, preferring the inline form
// on a tie.
func solveBars(ctx style.StyleContext, bridge layout.LayoutCalculator, mounts []source.MountView, icons *iconset.Set) (barsPlan, bool) {
	tiers := modekit.TiersDown(ctx, barsMaxTier)
	floor := len(tiers)
	for i, t := range tiers {
		if tierBelow(ctx, t, barsFloorTier) {
			floor = i
			break
		}
	}
	// Device icons come first: a view with every mount and an icon on each is
	// worth more than the same view in a slightly larger font. They are never
	// bought with a smaller font than barsFloorTier or with fewer mounts.
	if pl, ok := solveBarsWith(ctx, bridge, mounts, tiers[:floor], icons); ok {
		return pl, true
	}
	for _, pass := range [][]tiercatalog.Tier{tiers[:floor], tiers[floor:]} {
		for n := len(mounts); n >= 1; n-- {
			if pl, ok := solveBarsWith(ctx, bridge, mounts[:n], pass, nil); ok {
				return pl, true
			}
		}
	}
	return barsPlan{}, false
}

// solveBarsWith is the best plan for exactly these mounts within tiers: of the
// two forms, whichever fits the larger font, inline on a tie. icons is the
// icon font to draw a device icon on every row with, or nil for none.
func solveBarsWith(ctx style.StyleContext, bridge layout.LayoutCalculator, mounts []source.MountView, tiers []tiercatalog.Tier, icons *iconset.Set) (barsPlan, bool) {
	inline, okI := fitBars(ctx, bridge, mounts, formInline, tiers, icons)
	stacked, okS := fitBars(ctx, bridge, mounts, formStacked, tiers, icons)
	switch {
	case okI && (!okS || inline.rank <= stacked.rank):
		return inline, true
	case okS:
		return stacked, true
	}
	return barsPlan{}, false
}

// fitBars returns the first tier, largest first, at which these mounts fit in
// the given form: the widest row plus a minimum bar, and the icon column when
// icons is not nil, fits the width, and every row fits the height. With
// icons, a tier whose rows are too short for the icons is skipped.
func fitBars(ctx style.StyleContext, bridge layout.LayoutCalculator, mounts []source.MountView, form barsForm, tiers []tiercatalog.Tier, icons *iconset.Set) (barsPlan, bool) {
	pl := barsPlan{mounts: mounts, form: form, nameW: widestName(mounts)}
	nRows := len(mounts) * pl.rowsPerMount()
	for rank, tier := range tiers {
		m := ctx.Metrics(tier)
		if !m.Usable() {
			continue
		}
		pl.icon = nil
		iconCol := 0
		if icons != nil {
			ip, ok := fitIcons(icons, mountKinds(mounts), m.RowHeight(), iconGap(m), rowIconScale)
			if !ok {
				continue
			}
			pl.icon, iconCol = &ip, ip.col
		}
		if iconCol+m.TextWidth(strings.Repeat("M", pl.blockChars())) > bridge.AvailableContentWidth() {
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

	wOx, _ := bridge.ContentOrigin()
	ox := int(wOx) // world pixels
	iconCol := 0
	if pl.icon != nil {
		iconCol = pl.icon.col
	}
	barX0 := ox + iconCol + pl.m.TextWidth(strings.Repeat("M", pl.barTextChars())) + barGutterChars*pl.m.Advance()
	barX1 := ox + bridge.AvailableContentWidth()
	barH := ctx.Entry(pl.tier).GlyphHeight
	if barH <= 0 || barH > pl.m.RowHeight() {
		barH = pl.m.RowHeight()
	}

	vd := style.ViewData{Text: solvedBlock(pl.result, barsPaddingPct)}
	addRow := func(text string, col color.Color) {
		vd.Text.Rows = append(vd.Text.Rows, style.Row{Text: text, Font: pl.m, X: layout.TTYX(iconCol), Height: rowHeightAt(pl.result, len(vd.Text.Rows), pl.m), Color: col})
	}
	for i, m := range pl.mounts {
		fill := m.Percent()
		col := usageColor(m.Pressure, isColor)
		if pl.icon != nil {
			// The icon sits on the row that carries the name.
			if sp := pl.icon.sprite(m.Disk.Kind, bands[len(vd.Text.Rows)], ox, col, fmt.Sprintf("storage-icon-%d", i)); sp != nil {
				vd.Sprites = append(vd.Sprites, *sp)
			}
		}
		if pl.form == formStacked {
			addRow(mountName(m), col)
			addRow(fmt.Sprintf("%*s", pctChars, pctText(fill)), col)
		} else {
			addRow(fmt.Sprintf("%-*s %*s", pl.nameW, mountName(m), pctChars, pctText(fill)), col)
		}

		band := bands[len(vd.Text.Rows)-1] // the row holding the percentage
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
func placeBarOnly(ctx style.StyleContext, bridge layout.LayoutCalculator, m source.MountView) style.ViewData {
	isColor := isColorPanel(ctx)
	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	area := image.Rect(ox, oy, ox+bridge.AvailableContentWidth(), oy+bridge.AvailableContentHeight())
	var vd style.ViewData
	if bar := usageBar(area, m.Percent(), usageColor(m.Pressure, isColor), isColor); bar != nil {
		bar.Label = "storage-bar-0"
		vd.Sprites = append(vd.Sprites, *bar)
	}
	modekit.GuardEmptyItems(&vd)
	return vd
}

// solvedBlock is an empty text block carrying the row solver's geometry;
// the caller appends the rows.
func solvedBlock(res layout.RowsResult, paddingPct int) style.TextBlock {
	return style.TextBlock{OffsetY: res.OffsetY, Spacing: res.Spacing, Visible: res.VisibleCount, PaddingPct: paddingPct}
}

// rowHeightAt is the solved height of row i, or m's row height when the
// solver gave it none.
func rowHeightAt(res layout.RowsResult, i int, m layout.Metrics) int {
	if i < len(res.RowHeights) {
		return res.RowHeights[i]
	}
	return m.RowHeight()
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

// mountKinds is the hardware kind of each mount's disk.
func mountKinds(mounts []source.MountView) []host.DiskKind {
	kinds := make([]host.DiskKind, len(mounts))
	for i, m := range mounts {
		kinds[i] = m.Disk.Kind
	}
	return kinds
}

// widestName returns the longest mount name among mounts, in characters.
func widestName(mounts []source.MountView) int {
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
func mountName(m source.MountView) string {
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
			if x == t {
				return i
			}
		}
		return -1
	}
	return rank(a) < rank(b)
}
