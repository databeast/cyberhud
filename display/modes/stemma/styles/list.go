package styles

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
)

// statusIconWidth is the width in pixels of the check / error status icon.
const statusIconWidth = 8

// minLeadCells is the least number of cells a row reserves at its left: the
// room for the status icon, or for the "+ " / "- " mark of a row without one.
const minLeadCells = 2

// listPlan is the solved list: the font, the text of every row that fits, and
// the row solver's answer for that block.
type listPlan struct {
	tier   tiercatalog.Tier
	m      layout.Metrics
	texts  []string // one per visible row, lead cells included
	widest int      // the widest text, in runes
	result layout.RowsResult
}

// listBuild is the list engine: one row per device with its status icon at
// the left, the whole block centered on the panel.
//
// It takes the largest font at which every row fits the panel's width and the
// block fits its height. Within a font, each row gives up detail before it
// gives up legibility: the source offers its text most detailed first (bus,
// address, name, then shorter forms) and the row takes the first that fits.
// Only when no font fits every row does the smallest font show the rows that
// do fit, clipping any row still too wide.
func listBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(listPaddingPct)
	if bridge.AvailableContentWidth() <= 0 || bridge.AvailableContentHeight() <= 0 {
		vd := style.ViewData{}
		style.GuardEmptyItems(&vd)
		return vd
	}
	if len(snap.Rows) == 0 {
		return noDevices(ctx, p)
	}

	pl := solveList(ctx, bridge, snap, p.ceiling())
	vd := placeList(bridge, snap, pl)
	vd.PaddingPct = listPaddingPct
	style.GuardEmptyItems(&vd)
	return vd
}

// solveList finds the largest tier at which the whole list fits, or else the
// smallest tier's best effort.
func solveList(ctx style.StyleContext, bridge layout.LayoutCalculator, snap source.Snapshot, ceiling tiercatalog.Tier) listPlan {
	tiers := tiersDown(ctx, ceiling)
	var pl listPlan
	for _, tier := range tiers {
		m := ctx.Metrics(tier)
		if !m.Usable() {
			continue
		}
		var ok bool
		pl, ok = planAt(bridge, snap, tier, m)
		if ok {
			return pl
		}
	}
	return pl
}

// planAt lays the list out at one tier. ok reports that every row fit without
// clipping and the whole block fit the height.
func planAt(bridge layout.LayoutCalculator, snap source.Snapshot, tier tiercatalog.Tier, m layout.Metrics) (listPlan, bool) {
	width := bridge.AvailableContentWidth()
	cells := max(iconWidthInGlyphs(m.Advance()), minLeadCells)

	texts := make([]string, len(snap.Rows))
	widest := 0
	allFit := true
	for i, r := range snap.Rows {
		lead := leadText(r, cells)
		text := lead + r.Candidates[len(r.Candidates)-1]
		fit := false
		for _, c := range r.Candidates {
			if m.Fits(lead+c, width) {
				text, fit = lead+c, true
				break
			}
		}
		if !fit {
			allFit = false
			text = m.Clip(text, width)
		}
		texts[i] = text
		widest = max(widest, len([]rune(text)))
	}

	inputs := make([]layout.RowInput, len(texts))
	for i := range inputs {
		inputs[i] = layout.RowInput{TextLen: widest, Font: m}
	}
	res := bridge.LayoutRows(inputs)
	ok := allFit && res.VisibleCount >= len(texts)
	if res.VisibleCount < len(texts) {
		texts = texts[:res.VisibleCount]
	}
	return listPlan{tier: tier, m: m, texts: texts, widest: widest, result: res}, ok
}

// leadText is the cells a row reserves at its left. A row with a status icon
// leaves them blank for the icon to cover; one without shows its plain mark.
func leadText(r source.Row, cells int) string {
	if r.Icon != nil {
		return strings.Repeat(" ", cells)
	}
	return r.Mark + strings.Repeat(" ", cells-len(r.Mark))
}

// iconWidthInGlyphs returns the number of glyph cells consumed by the status
// icon: ceil(statusIconWidth / glyphAdvance). Returns 0 when glyphAdvance is
// zero.
func iconWidthInGlyphs(glyphAdvance int) int {
	if glyphAdvance <= 0 {
		return 0
	}
	return int(math.Ceil(float64(statusIconWidth) / float64(glyphAdvance)))
}

// placeList turns a plan into a view: the rows, their colors, and a status
// icon centered in the left cells of each row's band.
func placeList(bridge layout.LayoutCalculator, snap source.Snapshot, pl listPlan) style.ViewData {
	n := len(pl.texts)
	items := make([]string, n)
	colors := make([]color.Color, n)
	tiers := make([]tiercatalog.Tier, n)
	offsets := make([]style.TTYX, n)
	for i := range pl.texts {
		items[i] = pl.texts[i]
		colors[i] = snap.Rows[i].Color
		tiers[i] = pl.tier
		if i < len(pl.result.Offsets) {
			offsets[i] = pl.result.Offsets[i]
		}
	}

	vd := style.ViewData{
		Items:        items,
		Colors:       colors,
		Tiers:        tiers,
		LineOffsets:  offsets,
		OffsetY:      pl.result.OffsetY,
		RowHeights:   pl.result.RowHeights,
		Spacing:      pl.result.Spacing,
		VisibleCount: pl.result.VisibleCount,
	}

	if snap.HasIcons {
		// Each row's band is where the renderer draws it, so an icon centered
		// in its band lines up with the row's text.
		var x style.TTYX
		if len(offsets) > 0 {
			x = offsets[0]
		}
		origin := bridge.TTYToPixel(x, pl.result.OffsetY)
		comp := widgets.NewCompositor(widgets.SuppressionContext{
			Slow:            false,
			AvailableWidth:  bridge.AvailableContentWidth(),
			AvailableHeight: bridge.AvailableContentHeight(),
		})
		y := origin.Y
		for i := 0; i < n; i++ {
			rh := 0
			if i < len(pl.result.RowHeights) {
				rh = pl.result.RowHeights[i]
			}
			icon := &statusIcon{row: snap.Rows[i]}
			iconH := 0
			if icon.row.Icon != nil {
				iconH = icon.row.Icon.Bounds().Dy()
			}
			icon.pos = image.Pt(origin.X, y+max(0, (rh-iconH)/2))
			comp.Add(icon)
			y += rh + pl.result.Spacing
		}
		vd.Sprites = comp.Sprites()
	}
	return vd
}

// statusIcon is one device's status icon as a widgets.Renderable.
type statusIcon struct {
	row source.Row
	pos image.Point
}

// RenderFrame produces the icon's Sprite, or nil when the icon did not resolve.
func (s *statusIcon) RenderFrame() *widgets.Sprite {
	if s.row.Icon == nil {
		return nil
	}
	return &widgets.Sprite{
		Image:    s.row.Icon,
		Position: s.pos,
		Label:    s.row.Label,
	}
}
