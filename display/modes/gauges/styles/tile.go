package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/led"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/display/widgets/sparkline"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
	"github.com/databeast/cyberhud/display/widgets/textsprite"
)

// tile draws one gauge inside r. It tries the gauge with its label and
// number, then without the label, then the widget alone: a tile too small
// for the text still shows the gauge.
func (e *engine) tile(g source.ResolvedGauge, r image.Rectangle) []widgets.Sprite {
	label := e.set.ShowLabels && g.Label != ""
	for _, show := range [][2]bool{{label, e.set.ShowValues}, {false, e.set.ShowValues}, {false, false}} {
		if sprites, ok := e.compose(g, r, show[0], show[1]); ok {
			return sprites
		}
	}
	return nil
}

// compose lays out the gauge in r with or without its label and number. ok is
// false when the widget would not fit what is left.
func (e *engine) compose(g source.ResolvedGauge, r image.Rectangle, label, value bool) ([]widgets.Sprite, bool) {
	switch g.Type {
	case source.Readout:
		return e.composeReadout(g, r, label)
	case source.Linear, source.Segmented, source.Sparkline:
		return e.composeBar(g, r, label, value)
	default:
		return e.composeRound(g, r, label, value)
	}
}

// composeBar is a wide gauge: a bar, with the label and number on one row
// above it when they fit side by side, or the label above and the number
// below when they do not. The whole is centred in the tile.
func (e *engine) composeBar(g source.ResolvedGauge, r image.Rectangle, label, value bool) ([]widgets.Sprite, bool) {
	w, h := r.Dx(), r.Dy()
	base := rowH(e.face(e.labelCeil))
	minThick, prefThick := 3, max(6, base)
	if g.Type == source.Sparkline {
		minThick, prefThick = 6, base*4
	}

	const (
		none = iota
		header
		stacked
		labelOnly
		valueOnly
	)
	arrangement := none
	var (
		headFace, labelFace, valueFace font.Face
		valueText                      string
		textH                          int // vertical space the text takes, gaps included
	)
	vals := e.valueTexts(g)
	switch {
	case label && value:
		if f, v, ok := e.pair(g.Label, vals, w, e.labelCeil); ok {
			arrangement, headFace, valueText = header, f, v
			textH = rowH(f) + textGapPx
		} else {
			arrangement = stacked
			labelFace, _ = e.ladder(g.Label, w, e.labelCeil)
			valueFace, valueText = e.fit(vals, w, e.valueCeil)
			textH = rowH(labelFace) + rowH(valueFace) + 2*textGapPx
		}
	case label:
		arrangement = labelOnly
		labelFace, _ = e.ladder(g.Label, w, e.labelCeil)
		textH = rowH(labelFace) + textGapPx
	case value:
		arrangement = valueOnly
		valueFace, valueText = e.fit(vals, w, e.valueCeil)
		textH = rowH(valueFace) + textGapPx
	}

	thick := min(prefThick, h-textH)
	if thick < minThick {
		return nil, false
	}
	y := r.Min.Y + (h-(textH+thick))/2
	fill := e.fill(g)
	row := func(f font.Face) image.Rectangle {
		b := image.Rect(r.Min.X, y, r.Max.X, y+rowH(f))
		y += rowH(f) + textGapPx
		return b
	}

	var out []widgets.Sprite
	switch arrangement {
	case header:
		b := row(headFace)
		out = append(out, drawText(g.Label, headFace, b, textlabel.Left, white)...)
		out = append(out, drawText(valueText, headFace, b, textlabel.Right, fill)...)
	case stacked, labelOnly:
		out = append(out, drawText(g.Label, labelFace, row(labelFace), textlabel.Left, white)...)
	case valueOnly:
		out = append(out, drawText(valueText, valueFace, row(valueFace), textlabel.Right, fill)...)
	}

	bar := image.Rect(r.Min.X, y, r.Max.X, y+thick)
	y += thick + textGapPx
	if sp := e.barSprite(g, bar); sp != nil {
		out = append(out, *sp)
	}
	if arrangement == stacked {
		out = append(out, drawText(valueText, valueFace, row(valueFace), textlabel.Right, fill)...)
	}
	return out, true
}

// barSprite draws a horizontal bar-like gauge (linear, segmented or
// sparkline) in b.
func (e *engine) barSprite(g source.ResolvedGauge, b image.Rectangle) *widgets.Sprite {
	switch g.Type {
	case source.Sparkline:
		data := g.History
		if len(data) == 0 {
			data = []float64{g.Fraction}
		}
		return sparkline.Render(sparkline.Config{
			Data: data, Style: sparkline.Line, Bounds: b,
			Foreground: e.fill(g), Background: e.track(),
		})
	case source.Segmented:
		return progressbar.Render(e.barConfig(g, progressbar.Segmented, b))
	}
	return progressbar.Render(e.barConfig(g, progressbar.Linear, b))
}

// barConfig is the progress bar of g drawn as shape in b: its fill and track,
// its thresholds as ticks, and on a 1-bit panel an outline so the empty part
// of the track still shows.
func (e *engine) barConfig(g source.ResolvedGauge, shape progressbar.Style, b image.Rectangle) progressbar.Config {
	cfg := progressbar.Config{
		Style:      shape,
		Value:      g.Fraction,
		Bounds:     b,
		Foreground: e.fill(g),
		Background: e.track(),
		Markers:    e.markers(g),
	}
	if shape == progressbar.Linear && !e.oneBit && min(b.Dx(), b.Dy()) >= 6 {
		cfg.RoundedCaps = true
	}
	if e.oneBit {
		cfg.BorderWidth, cfg.BorderColor = 1, white
	}
	return cfg
}

// markers are g's thresholds as ticks along its bar. They are white on every
// panel, so they show over the fill and the track alike.
func (e *engine) markers(g source.ResolvedGauge) []progressbar.ThresholdMarker {
	out := make([]progressbar.ThresholdMarker, 0, len(g.Marks))
	for _, m := range g.Marks {
		out = append(out, progressbar.ThresholdMarker{Value: m.At, Color: white})
	}
	return out
}

// composeRound is a gauge that wants room in both directions: a vertical
// bar, ring, arc, pie or lamp. The label sits above it and the number below
// it, or inside it when it is a ring or arc with a hole big enough.
func (e *engine) composeRound(g source.ResolvedGauge, r image.Rectangle, label, value bool) ([]widgets.Sprite, bool) {
	w := r.Dx()
	top, bottom := r.Min.Y, r.Max.Y
	fill := e.fill(g)

	var labelRow, inside, below []widgets.Sprite
	if label {
		f, _ := e.ladder(g.Label, w, e.labelCeil)
		labelRow = drawText(g.Label, f, image.Rect(r.Min.X, top, r.Max.X, top+rowH(f)), textlabel.Center, white)
		top += rowH(f) + textGapPx
	}
	if value {
		if inside = e.valueInside(g, image.Rect(r.Min.X, top, r.Max.X, bottom)); inside == nil {
			f, txt := e.fit(e.valueTexts(g), w, e.valueCeil)
			bottom -= rowH(f) + textGapPx
			below = drawText(txt, f, image.Rect(r.Min.X, bottom+textGapPx, r.Max.X, bottom+textGapPx+rowH(f)), textlabel.Center, fill)
		}
	}

	widget := e.roundWidget(g, image.Rect(r.Min.X, top, r.Max.X, bottom))
	if widget == nil {
		return nil, false
	}
	out := []widgets.Sprite{*widget}
	out = append(out, labelRow...)
	out = append(out, inside...)
	return append(out, below...), true
}

// minRoundPx is the side below which a ring, arc or pie is not drawn.
const minRoundPx = 12

// ringThickness is the width of a ring or arc of side s.
func ringThickness(s int) int { return max(2, s/6) }

// roundWidget draws g's widget inside area, centred, or returns nil when the
// area is too small for it.
func (e *engine) roundWidget(g source.ResolvedGauge, area image.Rectangle) *widgets.Sprite {
	centre := func(w, h int) image.Rectangle {
		x := area.Min.X + (area.Dx()-w)/2
		y := area.Min.Y + (area.Dy()-h)/2
		return image.Rect(x, y, x+w, y+h)
	}
	s := min(area.Dx(), area.Dy())

	switch g.Type {
	case source.VLinear:
		w := min(area.Dx(), max(8, rowH(e.face(e.labelCeil))))
		if w < 3 || area.Dy() < 10 {
			return nil
		}
		cfg := e.barConfig(g, progressbar.Linear, centre(w, area.Dy()))
		cfg.Orientation = progressbar.OrientVertical
		cfg.RoundedCaps = false
		return progressbar.Render(cfg)

	case source.LED:
		d := min(s, 64)
		if d < 4 {
			return nil
		}
		return led.Render(e.ledConfig(g, centre(d, d), d))

	default: // ring, arc, pie
		if s < minRoundPx {
			return nil
		}
		cfg := e.barConfig(g, progressbar.Ring, centre(s, s))
		cfg.BorderWidth = 0 // the outline is a rectangle; it would box the circle
		switch g.Type {
		case source.Arc:
			cfg.Style, cfg.Thickness, cfg.SweepAngle = progressbar.Arc, ringThickness(s), 270
		case source.Pie:
			cfg.Style = progressbar.Pie
		default:
			cfg.Thickness = ringThickness(s)
		}
		return progressbar.Render(cfg)
	}
}

// ledConfig is the lamp of g: off when it is stale or reads zero, warning
// when it is past a warning threshold, and lit otherwise (red when past a
// critical one).
func (e *engine) ledConfig(g source.ResolvedGauge, b image.Rectangle, diameter int) led.Config {
	cfg := led.Config{
		Shape:        led.Circle,
		State:        led.On,
		Brightness:   -1, // the discrete State
		Diameter:     diameter,
		Bounds:       b,
		Foreground:   e.fill(g),
		WarningColor: white,
		BorderWidth:  1,
		BorderColor:  white,
	}
	if e.color {
		cfg.WarningColor = warnColor
		cfg.BorderColor = trackBG
	}
	switch {
	case g.Stale || (g.Fraction == 0 && g.Level == source.LevelNormal):
		cfg.State = led.Off
	case g.Level == source.LevelWarn:
		cfg.State = led.Warning
	}
	return cfg
}

// valueInside is g's number drawn inside the hole of its ring or arc, or nil
// when g is another type or the hole is too small to read a number in. area
// is where the widget will go.
func (e *engine) valueInside(g source.ResolvedGauge, area image.Rectangle) []widgets.Sprite {
	if g.Type != source.Ring && g.Type != source.Arc {
		return nil
	}
	s := min(area.Dx(), area.Dy())
	if s < 2*minRoundPx {
		return nil
	}
	// The box is the largest 4:3 rectangle that sits inside the hole's circle.
	hole := float64(s)/2 - float64(ringThickness(s))
	box := image.Pt(int(1.44*hole), int(1.08*hole))
	txt := e.valueText(g)
	face := textsprite.Fit(e.ctx.Catalog(), fontFamily, txt, box)
	if face == nil {
		return nil
	}
	cx, cy := area.Min.X+area.Dx()/2, area.Min.Y+area.Dy()/2
	x, y := cx-box.X/2, cy-box.Y/2
	return drawText(txt, face, image.Rect(x, y, x+box.X, y+box.Y), textlabel.Center, e.fill(g))
}

// composeReadout is the number alone, as large as the tile allows, under the
// label.
func (e *engine) composeReadout(g source.ResolvedGauge, r image.Rectangle, label bool) ([]widgets.Sprite, bool) {
	top := r.Min.Y
	var out []widgets.Sprite
	if label {
		f, _ := e.ladder(g.Label, r.Dx(), e.labelCeil)
		out = drawText(g.Label, f, image.Rect(r.Min.X, top, r.Max.X, top+rowH(f)), textlabel.Center, white)
		top += rowH(f) + textGapPx
	}
	area := image.Rect(r.Min.X, top, r.Max.X, r.Max.Y)
	if area.Dy() < 1 {
		return nil, false
	}
	txt := e.valueText(g)
	f := textsprite.Fit(e.ctx.Catalog(), fontFamily, txt, image.Pt(area.Dx(), area.Dy()))
	if f == nil {
		if label {
			return nil, false // try again without the label's row
		}
		f, _ = e.ladder(txt, area.Dx(), e.labelCeil) // the smallest face, clipped
	}
	return append(out, drawText(txt, f, area, textlabel.Center, e.fill(g))...), true
}
