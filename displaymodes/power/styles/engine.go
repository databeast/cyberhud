package styles

import (
	"image"
	"image/color"
	"strconv"
	"time"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	scolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/iconset"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/greeble"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
	"github.com/databeast/cyberhud/display/widgets/sweep"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
	"github.com/databeast/cyberhud/displaymodes/power/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// powerPaddingPct keeps the composition off the panel edges (bezels).
const powerPaddingPct = 4

// TinyPanel is the shorter side, in pixels, under which a panel has no room
// for decoration: no brackets and no wallpaper.
const TinyPanel = 48

// Sizes of the voltage graph and the pip strip. Both need a panel at least
// this big, and the graph takes a quarter of the height.
const (
	graphMinW = 64
	graphMinH = 72
	minGraphH = 16

	pipsMinW = 40
	pipsMinH = 64
	minPipsH = 6
	maxPipsH = 14

	// besideMinW is the narrowest panel that has room for the status glyph
	// beside the text.
	besideMinW = 160
	// maxGlyphScale caps how many times the status glyph is magnified.
	maxGlyphScale = 5
)

// fitMode says which text form a row may use.
type fitMode int

const (
	// fullText uses each row's full text only.
	fullText fitMode = iota
	// withShort lets a row fall back to its short form.
	withShort
)

// fitted is a line of text that fits its font, with its severity and icon.
type fitted struct {
	text string
	sev  host.Severity
	icon rune
}

// plan is the tiers and text the engine settled on.
type plan struct {
	headTier, rowTier tiercatalog.Tier
	head              fitted
	rows              []fitted
	// iconCol is the width of the icon column before each row, 0 when the
	// rows have no icons.
	iconCol int
}

// glyphMode is where the status glyph goes.
type glyphMode int

const (
	glyphNone glyphMode = iota
	// glyphAbove puts the glyph over the headline, centred.
	glyphAbove
	// glyphBeside puts the glyph left of the text, centred on it.
	glyphBeside
)

// extras is the decoration a layout attempt reserves room for.
type extras struct {
	glyph        glyphMode
	scale        int
	pips, graph  bool
	glyphSize    image.Point // the glyph's size at scale, ink only
	// pipsH and graphH are the heights the pip strip and the graph take, gaps
	// included; pipSz is a pip's edge.
	pipsH, graphH, pipSz int
}

// build is the shared engine. The eye lands at the centre of a display, so the
// headline sits in the centre of the panel in the largest font that fits, with
// the rows beneath it in one smaller uniform font. Each row is the full text
// when it fits and its short form when it does not; a row that fits neither
// way is dropped, never clipped. Rows shed from the end, so the least
// important go first.
//
// Around the text the engine places what the panel has room for, most
// valuable first, and drops them in reverse when text needs the room:
//
//   - the status glyph, large, over the headline (or beside it on a wide,
//     short panel), blinking while the state is critical;
//   - a strip of pips under the text: the four throttle conditions, or the
//     segments of the battery's charge;
//   - the battery voltage history as a line along the bottom edge;
//   - an icon before each row, on panels whose rows are tall enough;
//   - corner brackets, tinted by severity, that breathe on a fast panel and
//     extend out of the corners on entrance;
//   - scanline sweeps over the headline when it changes and over the whole
//     panel when a power event arrives.
//
// A panel too small for even the headline's short form shows a bar in the
// headline's severity color.
func build(v source.View, ctx style.StyleContext, p Params) (vd style.ViewData) {
	vd.Accent = scolor.AccentOf(sevColor(v.Headline.Severity, v.Accent, ctx))
	defer func() { addChrome(&vd, v, ctx, p) }()

	if v.Empty != "" {
		vd.Text = modekit.Message(ctx, v.Empty).Text
		return vd
	}
	bridge := ctx.Layout(powerPaddingPct)
	wOx, wOy := bridge.ContentOrigin()
	ox, oy := int(wOx), int(wOy) // world pixels
	w, h := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if w < 1 || h < 1 {
		vd.Text = modekit.Message(ctx, "(too small)").Text
		return vd
	}
	area := image.Rect(ox, oy, ox+w, oy+h)

	icons := iconset.New(ctx, "power status icons")
	tiers := tiersDown(ctx, p.MaxTier)
	for _, ex := range candidates(v, p, icons, w, h) {
		textH := h - ex.graphH - ex.pipsH
		textW := w
		if ex.glyph == glyphAbove {
			textH -= ex.glyphSize.Y + glyphGap(ex.glyphSize.Y)
		}
		if ex.glyph == glyphBeside {
			textW -= ex.glyphSize.X + glyphGap(ex.glyphSize.X)
		}
		pl, ok := solve(v, ctx, icons, tiers, textW, textH)
		if !ok {
			continue
		}
		place(&vd, pl, ex, v, ctx, icons, area)
		return vd
	}
	vd = barOnly(v.Headline.Severity, v.Accent, ctx, area)
	vd.Accent = scolor.AccentOf(sevColor(v.Headline.Severity, v.Accent, ctx))
	return vd
}

// candidates are the layouts to try, most decorated first.
func candidates(v source.View, p Params, icons *iconset.Set, w, h int) []extras {
	var out []extras
	graphH := graphHeight(v, p, w, h)
	pipsH := pipsHeight(v, p, w, h)
	trims := []struct{ pips, graph bool }{{true, true}, {true, false}, {false, false}}
	add := func(glyph glyphMode, scale int, size image.Point) {
		seen := map[[2]bool]bool{}
		for _, t := range trims {
			ex := extras{glyph: glyph, scale: scale, glyphSize: size}
			if t.pips && pipsH > 0 {
				ex.pips, ex.pipsH, ex.pipSz = true, pipsH, pipSize(h)
			}
			if t.graph && graphH > 0 {
				ex.graph, ex.graphH = true, graphH
			}
			if k := [2]bool{ex.pips, ex.graph}; !seen[k] {
				seen[k] = true
				out = append(out, ex)
			}
		}
	}
	if !p.NoGlyph && v.Glyph != 0 && icons.OK() {
		ink := icons.Bounds(v.Glyph)
		if !ink.Empty() {
			for s := glyphScaleFor(ink, w, h, glyphAbove); s >= 1; s-- {
				add(glyphAbove, s, icons.Size(v.Glyph, s))
			}
			if w >= besideMinW {
				for s := glyphScaleFor(ink, w, h, glyphBeside); s >= 1; s-- {
					add(glyphBeside, s, icons.Size(v.Glyph, s))
				}
			}
		}
	}
	add(glyphNone, 0, image.Point{})
	return out
}

// glyphScaleFor is the largest whole scale of a glyph that leaves the text
// room: over the headline it may take up to 38% of the height and half the
// width, and beside it 60% of the height and a quarter of the width.
func glyphScaleFor(ink image.Rectangle, w, h int, mode glyphMode) int {
	maxH, maxW := h*38/100, w/2
	if mode == glyphBeside {
		maxH, maxW = h*60/100, w/4
	}
	s := min(maxH/ink.Dy(), maxW/ink.Dx(), maxGlyphScale)
	return max(s, 0)
}

// glyphGap is the space between the glyph and the text.
func glyphGap(size int) int { return max(3, size/6) }

// graphHeight is the height the voltage graph takes, its gap included, or 0
// when the view has no graph or the panel has no room for one.
func graphHeight(v source.View, p Params, w, h int) int {
	if p.NoGraph || len(v.Graph) < 2 || w < graphMinW || h < graphMinH {
		return 0
	}
	return max(minGraphH, h/4)
}

// graphGap is the space between the text and the graph.
func graphGap(graphH int) int { return max(2, graphH/6) }

// pipsHeight is the height the pip strip takes, its gap included, or 0 when
// the view has no pips or the panel has no room for them.
func pipsHeight(v source.View, p Params, w, h int) int {
	if p.NoPips || len(v.Pips) == 0 || w < pipsMinW || h < pipsMinH {
		return 0
	}
	return pipSize(h) + pipsGap(pipSize(h))
}

// pipSize is the edge of a pip on a panel with h pixels of content height.
func pipSize(h int) int { return min(maxPipsH, max(minPipsH, h/14)) }

// pipsGap is the space between the text and the pip strip.
func pipsGap(size int) int { return max(3, size/2) }

// tiersDown is the catalog's distinct fonts from the ceiling down, largest
// first. A zero ceiling is the largest tier.
func tiersDown(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	if ceiling == "" {
		ceiling = tiercatalog.TierHuge
	}
	if t := modekit.TiersDown(ctx, ceiling); len(t) > 0 {
		return t
	}
	all := ctx.FontCatalog().Tiers() // ascending
	out := make([]tiercatalog.Tier, 0, len(all))
	for i := len(all) - 1; i >= 0; i-- {
		out = append(out, all[i])
	}
	return out
}

// solve picks the fonts and the text: the largest rows font at which every row
// fits in its full text, then at which every row fits using short forms, and
// at the smallest font shedding rows from the end. The headline takes the
// largest font no smaller than the rows' that fits above them.
func solve(v source.View, ctx style.StyleContext, icons *iconset.Set, tiers []tiercatalog.Tier, w, h int) (plan, bool) {
	if len(tiers) == 0 || w < 1 || h < 1 {
		return plan{}, false
	}
	for _, mode := range []fitMode{fullText, withShort} {
		for ri := range tiers {
			if pl, ok := solveAt(v, ctx, icons, tiers, ri, mode, false, w, h); ok {
				return pl, true
			}
		}
	}
	return solveAt(v, ctx, icons, tiers, len(tiers)-1, withShort, true, w, h)
}

// rowIconGap is the space between a row's icon and its text.
const rowIconGap = 4

// iconColumn is the width of the icon column for rows in a font of rowH
// pixels, or 0 when no row has an icon or the font is too short for one.
func iconColumn(rows []source.Row, icons *iconset.Set, rowH int) int {
	col := 0
	for _, r := range rows {
		if r.Icon == 0 {
			continue
		}
		ink := icons.Bounds(r.Icon)
		if ink.Empty() || ink.Dy() > rowH {
			return 0
		}
		col = max(col, ink.Dx())
	}
	if col == 0 {
		return 0
	}
	return col + rowIconGap
}

// solveAt tries the rows at tiers[ri]. With shed set, rows that do not fit
// are dropped from the end rather than failing the attempt, and the smallest
// headline is tried first so that as many rows as possible survive.
func solveAt(v source.View, ctx style.StyleContext, icons *iconset.Set, tiers []tiercatalog.Tier, ri int, mode fitMode, shed bool, w, h int) (plan, bool) {
	rm := ctx.Metrics(tiers[ri])
	iconCol := iconColumn(v.Rows, icons, rm.RowHeight())
	rows, all := fitRows(v.Rows, rm, w-iconCol, mode)
	if !all && !shed {
		return plan{}, false
	}
	try := func(hi int, headMode fitMode) (plan, bool) {
		hm := ctx.Metrics(tiers[hi])
		head, ok := fitRow(v.Headline, hm, w, headMode)
		if !ok {
			return plan{}, false
		}
		for n := len(rows); n >= 0; n-- {
			if blockHeight(hm.RowHeight(), rm.RowHeight(), n) <= h {
				return plan{headTier: tiers[hi], rowTier: tiers[ri], head: head, rows: rows[:n], iconCol: iconCol}, true
			}
			if !shed {
				break
			}
		}
		return plan{}, false
	}
	// The headline is the one line that must be shown, so after every font has
	// been tried with its full text, its short form is allowed. In shed mode
	// the smallest font is tried first so that as many rows as possible
	// survive; otherwise the largest.
	first, last, step := 0, ri, 1
	if shed {
		first, last, step = ri, 0, -1
	}
	for _, headMode := range []fitMode{fullText, withShort} {
		for hi := first; hi != last+step; hi += step {
			if pl, ok := try(hi, headMode); ok {
				return pl, true
			}
		}
	}
	return plan{}, false
}

// fitRows is the rows that fit width in font m, in mode's text forms, and
// whether every row did.
func fitRows(rows []source.Row, m layout.Metrics, width int, mode fitMode) ([]fitted, bool) {
	var out []fitted
	all := true
	for _, r := range rows {
		f, ok := fitRow(r, m, width, mode)
		if !ok {
			all = false
			continue
		}
		out = append(out, f)
	}
	return out, all
}

// fitRow is a row's text in the form mode allows that fits width in font m:
// the full text when it fits, else the short form when mode allows it.
func fitRow(r source.Row, m layout.Metrics, width int, mode fitMode) (fitted, bool) {
	switch {
	case m.Fits(r.Text, width):
		return fitted{text: r.Text, sev: r.Severity, icon: r.Icon}, true
	case mode == withShort && r.Short != "" && m.Fits(r.Short, width):
		return fitted{text: r.Short, sev: r.Severity, icon: r.Icon}, true
	}
	return fitted{}, false
}

// blockHeight is the height of a headline row over n rows, with a gap under
// the headline and a hairline between rows.
func blockHeight(headH, rowH, n int) int {
	if n == 0 {
		return headH
	}
	return headH + headGap(headH) + n*rowH + (n-1)*rowGap(rowH)
}

func headGap(headH int) int { return max(2, headH/3) }
func rowGap(rowH int) int   { return rowH / 6 }

// place draws the plan: the text block centred in the area left after the
// bottom bands, with the glyph over or beside it, then the bands.
func place(vd *style.ViewData, pl plan, ex extras, v source.View, ctx style.StyleContext, icons *iconset.Set, area image.Rectangle) {
	hm, rm := ctx.Metrics(pl.headTier), ctx.Metrics(pl.rowTier)
	blockH := blockHeight(hm.RowHeight(), rm.RowHeight(), len(pl.rows))
	colW := 0
	for _, r := range pl.rows {
		colW = max(colW, rm.TextWidth(r.text))
	}
	headW := hm.TextWidth(pl.head.text)
	textW := max(headW, pl.iconCol+colW)

	// The area the text and glyph share, above the bands at the bottom.
	region := image.Rect(area.Min.X, area.Min.Y, area.Max.X, area.Max.Y-ex.graphH-ex.pipsH)
	text := region
	y := region.Min.Y + (region.Dy()-blockH)/2

	switch ex.glyph {
	case glyphAbove:
		gap := glyphGap(ex.glyphSize.Y)
		total := ex.glyphSize.Y + gap + blockH
		top := region.Min.Y + (region.Dy()-total)/2
		placeGlyph(vd, v, ctx, icons, ex, image.Pt(region.Min.X+(region.Dx()-ex.glyphSize.X)/2, top))
		y = top + ex.glyphSize.Y + gap
	case glyphBeside:
		gap := glyphGap(ex.glyphSize.X)
		group := ex.glyphSize.X + gap + textW
		left := region.Min.X + (region.Dx()-group)/2
		placeGlyph(vd, v, ctx, icons, ex, image.Pt(left, region.Min.Y+(region.Dy()-ex.glyphSize.Y)/2))
		text = image.Rect(left+ex.glyphSize.X+gap, region.Min.Y, left+group, region.Max.Y)
	}

	label := func(s string, bounds image.Rectangle, tier tiercatalog.Tier, al textlabel.Alignment, col color.RGBA, name string) {
		if sp := textlabel.Render(textlabel.Config{
			Text:       s,
			Bounds:     bounds,
			Font:       textsprite.Face(ctx.Catalog(), "", tier),
			Alignment:  al,
			Foreground: col,
		}); sp != nil {
			sp.Label = name
			vd.Sprites = append(vd.Sprites, *sp)
		}
	}

	headX := text.Min.X + (text.Dx()-headW)/2
	headBand := image.Rect(headX, y, headX+headW, y+hm.RowHeight())
	label(pl.head.text, image.Rect(text.Min.X, y, text.Max.X, y+hm.RowHeight()), pl.headTier,
		textlabel.Center, sevColor(pl.head.sev, v.Accent, ctx), "power-headline")
	y += hm.RowHeight() + headGap(hm.RowHeight())

	x := text.Min.X + (text.Dx()-pl.iconCol-colW)/2
	for i, r := range pl.rows {
		if pl.iconCol > 0 && r.icon != 0 {
			if sp := icons.Sprite(r.icon, 1, sevColor(r.sev, v.Accent, ctx), "power-row-icon-"+strconv.Itoa(i+1)); sp != nil {
				b := sp.Image.Bounds()
				sp.Place = widgets.At(image.Pt(x+(pl.iconCol-rowIconGap-b.Dx())/2, y+(rm.RowHeight()-b.Dy())/2))
				vd.Sprites = append(vd.Sprites, *sp)
			}
		}
		label(r.text, image.Rect(x+pl.iconCol, y, x+pl.iconCol+colW, y+rm.RowHeight()), pl.rowTier,
			textlabel.Left, sevColor(r.sev, v.Accent, ctx), "power-row-"+strconv.Itoa(i+1))
		y += rm.RowHeight() + rowGap(rm.RowHeight())
	}

	bottom := area.Max.Y
	if ex.graph {
		gb := image.Rect(area.Min.X, bottom-ex.graphH+graphGap(ex.graphH), area.Max.X, bottom)
		if g := sparkline.Render(sparkline.Config{
			Data:       v.Graph,
			Style:      sparkline.Line,
			Bounds:     gb,
			Foreground: sevColor(v.Headline.Severity, v.Accent, ctx),
		}); g != nil {
			g.Label = "power-trend"
			vd.Sprites = append(vd.Sprites, *g)
		}
		bottom -= ex.graphH
	}
	if ex.pips {
		band := image.Rect(area.Min.X, bottom-ex.pipSz, area.Max.X, bottom)
		if sp := pipStrip(v, ctx, band, ex.pipSz); sp != nil {
			vd.Sprites = append(vd.Sprites, *sp)
		}
	}

	// Sweeps pass over the finished text, so they are added last.
	dissolve := texteffect.FadeStyleFor(ctx.Cap()) == texteffect.Dissolve
	if sp := sweep.Scanline(sweep.ScanlineConfig{
		Bounds: headBand.Inset(-2), Direction: sweep.Right, Color: sweepColor(ctx), Dissolve: dissolve,
	}, v.Frame.HeadlineSweep); sp != nil {
		sp.Label = "power-headline-sweep"
		vd.Sprites = append(vd.Sprites, *sp)
	}
	if sp := sweep.Scanline(sweep.ScanlineConfig{
		Bounds: area, Direction: sweep.Down, Color: sweepColor(ctx), Dissolve: dissolve,
	}, v.Frame.PanelSweep); sp != nil {
		sp.Label = "power-panel-sweep"
		vd.Sprites = append(vd.Sprites, *sp)
	}
}

// placeGlyph draws the status glyph with its top-left at at. A critical
// glyph blinks on a fast panel: it is left out in the unlit phase, and its
// space stays reserved.
func placeGlyph(vd *style.ViewData, v source.View, ctx style.StyleContext, icons *iconset.Set, ex extras, at image.Point) {
	if v.GlyphBlink && v.Frame.Unlit {
		return
	}
	sp := icons.Sprite(v.Glyph, ex.scale, sevColor(v.Headline.Severity, v.Accent, ctx), "power-glyph")
	if sp == nil {
		return
	}
	sp.Place = widgets.At(at)
	vd.Sprites = append(vd.Sprites, *sp)
}

// pipStrip is the view's pips in band, in the states greeble draws: a charge
// segment filled or filling, a throttle condition happening now (blinking) or
// seen since boot (solid, crossed). The blink phase is the frame's.
func pipStrip(v source.View, ctx style.StyleContext, band image.Rectangle, size int) *widgets.Sprite {
	states := make([]greeble.PipState, len(v.Pips))
	for i, s := range v.Pips {
		switch s {
		case source.PipFilled:
			states[i] = greeble.PipFilled
		case source.PipActive:
			states[i] = greeble.PipActive
		case source.PipSeen:
			states[i] = greeble.PipFailed
		}
	}
	warn := sevColor(max(host.SeverityWarn, v.Headline.Severity), v.Accent, ctx)
	sp := greeble.Pips(greeble.PipsConfig{
		Bounds:      band,
		States:      states,
		Size:        size,
		Color:       sevColor(host.SeverityOK, v.Accent, ctx),
		ActiveColor: warn,
		FailedColor: sevColor(host.SeverityWarn, v.Accent, ctx),
		ActiveLit:   !v.Frame.Unlit,
	})
	if sp != nil {
		sp.Label = "power-pips"
	}
	return sp
}

// addChrome adds the corner brackets framing the whole panel, tinted by
// severity. A panel with no room for decoration gets none.
func addChrome(vd *style.ViewData, v source.View, ctx style.StyleContext, p Params) {
	hints := ctx.Hints()
	panel := image.Rect(0, 0, hints.PixelWidth, hints.PixelHeight).Inset(ctx.Decor().Border.Inset())
	side := min(panel.Dx(), panel.Dy())
	if p.NoChrome || side < TinyPanel {
		return
	}
	col := sevColor(v.Headline.Severity, v.Accent, ctx)
	if v.Headline.Severity == host.SeverityOK && ctx.Cap() >= style.ColorSlow {
		col = scolor.Scale(col, 0.75)
	}
	breathe := 4 * time.Second
	if v.Headline.Severity == host.SeverityCritical {
		breathe = 1200 * time.Millisecond
	}
	if sp := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    panel,
		Inset:     max(2, side/60),
		Thickness: max(1, side/120),
		Color:     col,
		Breathe:   breathe,
		Retract:   v.Frame.ChromeRetract,
	}, ctx.FrameTime()); sp != nil {
		vd.Sprites = append(vd.Sprites, *sp)
	}
}

// sweepColor is the color of a scanline: warm white on a color panel, white
// elsewhere.
func sweepColor(ctx style.StyleContext) color.RGBA {
	if ctx.Cap() >= style.ColorSlow {
		return color.RGBA{R: 0xFF, G: 0xF0, B: 0xDC, A: 0xA0}
	}
	return color.RGBA{R: 255, G: 255, B: 255, A: 255}
}

// sevColor is the color of a severity: the accent when healthy, the warning
// and critical ramp colors otherwise, on panels that show color. Every other
// panel draws white, because a mid-gray vanishes on a 1-bit panel and the
// text already says what is wrong.
func sevColor(sev host.Severity, accent color.RGBA, ctx style.StyleContext) color.RGBA {
	if ctx.Cap() < style.ColorSlow {
		return color.RGBA{R: 255, G: 255, B: 255, A: 255}
	}
	switch sev {
	case host.SeverityCritical:
		return scolor.LoadRamp(1)
	case host.SeverityWarn:
		return scolor.LoadRamp(0.6)
	default:
		return accent
	}
}

// barOnly is the layout for a panel too small for text: the whole content
// area is one bar in the headline's severity color.
func barOnly(sev host.Severity, accent color.RGBA, ctx style.StyleContext, bounds image.Rectangle) style.ViewData {
	var vd style.ViewData
	if bar := progressbar.Render(progressbar.Config{
		Style:       progressbar.Linear,
		Orientation: progressbar.OrientHorizontal,
		Value:       1,
		Bounds:      bounds,
		Foreground:  sevColor(sev, accent, ctx),
		Background:  color.RGBA{A: 255},
	}); bar != nil {
		bar.Label = "power-status"
		vd.Sprites = append(vd.Sprites, *bar)
	}
	return vd
}
