package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	scolor "github.com/databeast/cyberhud/display/style/color"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
)

// fontFamily is the face every label and value is drawn in.
const fontFamily = "spleen"

// noGauges is what the panel says until the first gauge is pushed.
const noGauges = "NO GAUGES"

// gaugeBuild is the shared engine: it divides the panel into a grid of tiles
// and draws one gauge in each. Every panel's build function calls it, and may
// add to what it returns.
func gaugeBuild(v source.View, ctx style.StyleContext, p Params) style.ViewData {
	bridge := ctx.Layout(v.Settings.PaddingPct)
	areaW, areaH := bridge.AvailableContentWidth(), bridge.AvailableContentHeight()
	if areaW <= 0 || areaH <= 0 {
		return style.ViewData{}
	}
	if len(v.Gauges) == 0 {
		return modekit.Message(ctx, noGauges)
	}

	wx, wy := bridge.ContentOrigin()
	originX, originY := int(wx), int(wy) // world pixels

	gap := v.Settings.TileGapPx
	cols, rows := solveGrid(v.Gauges, areaW, areaH, gap, v.Settings.Columns, v.Settings.Rows)
	tileW := max(1, (areaW-gap*(cols-1))/cols)
	tileH := max(1, (areaH-gap*(rows-1))/rows)
	// Whole-pixel tiles leave a remainder; split it around the grid.
	originX += (areaW - (tileW*cols + gap*(cols-1))) / 2
	originY += (areaH - (tileH*rows + gap*(rows-1))) / 2

	e := newEngine(ctx, v.Settings, p)
	var sprites []widgets.Sprite
	for i := 0; i < min(len(v.Gauges), cols*rows); i++ {
		x := originX + (i%cols)*(tileW+gap)
		y := originY + (i/cols)*(tileH+gap)
		sprites = append(sprites, e.tile(v.Gauges[i], image.Rect(x, y, x+tileW, y+tileH))...)
	}
	if len(sprites) == 0 {
		return modekit.Message(ctx, noGauges)
	}
	return style.ViewData{Sprites: sprites, Accent: scolor.AccentOf(v.Settings.Accent.RGBA())}
}

// Colors a gauge is drawn in.
var (
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}

	// trackBG is the empty part of a gauge, so a gauge at zero still reads
	// as a meter and not as blank space.
	trackBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}

	// warnColor and critColor are the severity colors, the same amber and red
	// as the load ramp's.
	warnColor = scolor.LoadRamp(0.5)
	critColor = scolor.LoadRamp(1)
)

// textGapPx is the space between a tile's text rows and its widget.
const textGapPx = 1

// engine is one frame's drawing state: the panel's capability, the font
// ceilings and the faces looked up so far.
type engine struct {
	ctx       style.StyleContext
	set       source.Settings
	color     bool // the panel shows color
	oneBit    bool // the panel shows only on and off
	labelCeil tiercatalog.Tier
	valueCeil tiercatalog.Tier
	tiers     []tiercatalog.Tier // the region's catalog, smallest first
	faces     map[tiercatalog.Tier]font.Face
}

func newEngine(ctx style.StyleContext, set source.Settings, p Params) *engine {
	ceil := p.LabelTier
	if set.LabelTier != source.TierAuto && set.LabelTier != "" {
		ceil = tiercatalog.Tier(set.LabelTier)
	}
	if ceil == "" {
		ceil = tiercatalog.TierNormal
	}
	return &engine{
		ctx:       ctx,
		set:       set,
		color:     ctx.Cap() >= style.ColorSlow,
		oneBit:    ctx.Cap() < style.GrayscaleSlow,
		labelCeil: ceil,
		valueCeil: tierAbove(ceil),
		tiers:     ctx.Catalog().Tiers(),
		faces:     map[tiercatalog.Tier]font.Face{},
	}
}

// tierOrder is the font tiers from smallest to largest.
var tierOrder = []tiercatalog.Tier{
	tiercatalog.TierSmall, tiercatalog.TierNormal, tiercatalog.TierLarge,
	tiercatalog.TierHuge, tiercatalog.TierColossal, tiercatalog.TierFull,
}

func tierRank(t tiercatalog.Tier) int {
	for i, o := range tierOrder {
		if o == t {
			return i
		}
	}
	return -1
}

// tierAbove is the tier one larger than t, or t when it is the largest.
func tierAbove(t tiercatalog.Tier) tiercatalog.Tier {
	if r := tierRank(t); r >= 0 && r+1 < len(tierOrder) {
		return tierOrder[r+1]
	}
	return t
}

// face is the face of the engine's family at tier, the default face where
// the region has no catalog.
func (e *engine) face(t tiercatalog.Tier) font.Face {
	if f, ok := e.faces[t]; ok {
		return f
	}
	f := textsprite.Face(e.ctx.Catalog(), fontFamily, t)
	if f == nil {
		f = font.Default()
	}
	e.faces[t] = f
	return f
}

// descending calls fn with each catalog face at or below ceil, largest first,
// until fn accepts one. It reports whether one was accepted and returns the
// smallest face tried (or the ceiling's, with no catalog), for a caller that
// settles for it.
func (e *engine) descending(ceil tiercatalog.Tier, fn func(font.Face) bool) (font.Face, bool) {
	var smallest font.Face
	for i := len(e.tiers) - 1; i >= 0; i-- {
		if tierRank(e.tiers[i]) > tierRank(ceil) {
			continue
		}
		smallest = e.face(e.tiers[i])
		if fn(smallest) {
			return smallest, true
		}
	}
	if smallest == nil {
		smallest = e.face(ceil)
		return smallest, fn(smallest)
	}
	return smallest, false
}

// ladder is the largest face at or below ceil that draws text whole inside
// maxW, and whether one did. When none does it is the smallest face, which
// clips at the tile's edge: text is never shortened.
func (e *engine) ladder(text string, maxW int, ceil tiercatalog.Tier) (font.Face, bool) {
	return e.descending(ceil, func(f font.Face) bool { return faceWidth(f, text) <= maxW })
}

// fit is the first of candidates that ladder fits whole, with its face; when
// none does, the last candidate at the smallest face.
func (e *engine) fit(candidates []string, maxW int, ceil tiercatalog.Tier) (font.Face, string) {
	for _, c := range candidates {
		if f, ok := e.ladder(c, maxW, ceil); ok {
			return f, c
		}
	}
	last := candidates[len(candidates)-1]
	f, _ := e.ladder(last, maxW, ceil)
	return f, last
}

// pair is the face and value text that put label and a value on one row of
// width maxW, with a space between; ok is false when no face does.
func (e *engine) pair(label string, values []string, maxW int, ceil tiercatalog.Tier) (font.Face, string, bool) {
	for _, v := range values {
		if f, ok := e.descending(ceil, func(f font.Face) bool {
			return faceWidth(f, label)+faceWidth(f, "  ")+faceWidth(f, v) <= maxW
		}); ok {
			return f, v, true
		}
	}
	return nil, "", false
}

// faceWidth is the pixels text takes in f: the advance of every glyph but the
// last, plus the last one's ink.
func faceWidth(f font.Face, text string) int {
	n := len([]rune(text))
	if n == 0 {
		return 0
	}
	m := f.Metrics()
	return (n-1)*m.GlyphAdvance + m.GlyphWidth
}

// rowH is the height of a row of f's text.
func rowH(f font.Face) int {
	m := f.Metrics()
	if m.RowHeight > 0 {
		return m.RowHeight
	}
	return m.GlyphHeight
}

// drawText is s drawn in f inside bounds.
func drawText(s string, f font.Face, bounds image.Rectangle, a textlabel.Alignment, c color.RGBA) []widgets.Sprite {
	if s == "" {
		return nil
	}
	sp := textlabel.Render(textlabel.Config{Text: s, Bounds: bounds, Font: f, Alignment: a, Foreground: c})
	if sp == nil {
		return nil
	}
	return []widgets.Sprite{*sp}
}

// fill is the color a gauge's fill and number are drawn in. Panels that
// cannot show color draw white and let markers and "!" carry the level.
func (e *engine) fill(g source.ResolvedGauge) color.RGBA {
	if !e.color {
		return white
	}
	if g.Stale {
		return scolor.Dim(g.Accent.RGBA())
	}
	switch g.Level {
	case source.LevelCrit:
		return critColor
	case source.LevelWarn:
		return warnColor
	}
	return g.Accent.RGBA()
}

// track is the color of a gauge's empty part; the zero color, black, on a
// 1-bit panel, where a gray would vanish.
func (e *engine) track() color.RGBA {
	if e.oneBit {
		return color.RGBA{}
	}
	return trackBG
}

// valueText is the gauge's number as drawn. Where color cannot show the
// level, a leading "!" or "!!" does.
func (e *engine) valueText(g source.ResolvedGauge) string {
	if e.color || g.Stale {
		return g.Value
	}
	switch g.Level {
	case source.LevelCrit:
		return "!!" + g.Value
	case source.LevelWarn:
		return "!" + g.Value
	}
	return g.Value
}

// valueTexts are the ways to write the value, fullest first: with the
// gauge's status when it has one, then bare. A row takes the first that fits.
func (e *engine) valueTexts(g source.ResolvedGauge) []string {
	v := e.valueText(g)
	if g.Status == "" {
		return []string{v}
	}
	return []string{v + " " + g.Status, v}
}
