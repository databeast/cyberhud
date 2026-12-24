package styles

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/progressbar"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// Params tunes the shared engines for one panel. BuildFn is the style's own
// build function; it calls its sub-style's engine (or defaultBuild, for the
// plain per-panel style) and may add to or replace it.
type Params struct {
	BuildFn func(source.Snapshot, style.StyleContext, def) style.ViewData
}

// def is the declaration form of a vumeter style. The snapshot is the view:
// vumeter's styles read no policy.
type def struct {
	id style.ID
	p  Params
}

var _ style.Style[source.Snapshot] = def{}

func (d def) ID() style.ID                            { return d.id }
func (d def) Requirements() style.SurfaceRequirements { return d.id.Requirements() }

func (d def) Supports(hints textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), hints)
}

func (d def) Build(snap source.Snapshot, ctx style.StyleContext) style.ViewData {
	if d.p.BuildFn != nil {
		return d.p.BuildFn(snap, ctx, d)
	}
	return defaultBuild(snap, ctx, d.p)
}

// defaultBuild is the layout of the plain per-panel style (no sub-style
// suffix), which fitness selects when the user has not chosen a sub-style.
// The default is the segmented LED meter.
func defaultBuild(snap source.Snapshot, ctx style.StyleContext, p Params) style.ViewData {
	return segmentsBuild(snap, ctx, p)
}

// The meter's colors: a green body, an amber zone and a red top, on a dark
// track. Mono panels draw white instead (see levelColor).
var (
	vuGreen = color.RGBA{R: 0, G: 220, B: 70, A: 255}
	vuAmber = color.RGBA{R: 255, G: 176, B: 0, A: 255}
	vuRed   = color.RGBA{R: 255, G: 48, B: 32, A: 255}
	white   = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	trackBG = color.RGBA{R: 40, G: 40, B: 40, A: 255}
)

// zones are the meter's color stops along its whole length, 0 (floor) to 1
// (full scale): green to 62%, blending to amber by 78%, amber to 90%, then
// blending to red at the top.
var zones = []gradient.ColorStop{
	{Position: 0, Color: vuGreen},
	{Position: 0.62, Color: vuGreen},
	{Position: 0.78, Color: vuAmber},
	{Position: 0.90, Color: vuAmber},
	{Position: 1, Color: vuRed},
}

// colorAt is the meter's color at position pos along its length.
func colorAt(pos float64) color.RGBA {
	pos = max(0, min(1, pos))
	for i := 1; i < len(zones); i++ {
		a, b := zones[i-1], zones[i]
		if pos > b.Position {
			continue
		}
		span := b.Position - a.Position
		if span <= 0 {
			return b.Color
		}
		return mix(a.Color, b.Color, (pos-a.Position)/span)
	}
	return zones[len(zones)-1].Color
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	lerp := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.RGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: 255}
}

// isColorPanel reports whether the panel can render color.
func isColorPanel(ctx style.StyleContext) bool {
	return ctx.Cap() >= style.ColorSlow
}

// hasShades reports whether the panel can show intermediate brightness, which
// a color gradient needs to read.
func hasShades(ctx style.StyleContext) bool {
	return ctx.Cap() >= style.GrayscaleSlow
}

// levelColor is the color for a meter at level: its zone color on panels that
// can show shades, plain white on 1-bit panels.
func levelColor(level float64, ctx style.StyleContext) color.RGBA {
	if !hasShades(ctx) {
		return white
	}
	return colorAt(level)
}

// fullGradient is the zone gradient across a meter's whole length, for a bar
// drawn in fixed cells (a lit cell keeps its position's color). Nil on 1-bit
// panels.
func fullGradient(ctx style.StyleContext) *progressbar.GradientFill {
	if !hasShades(ctx) {
		return nil
	}
	return &progressbar.GradientFill{Stops: zones}
}

// fillGradient is the zone gradient squeezed into a bar filled to level, for
// a solid bar whose gradient spans its fill and not its track: each position
// keeps the color it has on the full scale. Nil on 1-bit panels or an empty
// bar.
func fillGradient(level float64, ctx style.StyleContext) *progressbar.GradientFill {
	if !hasShades(ctx) || level < 0.02 {
		return nil
	}
	stops := []gradient.ColorStop{{Position: 0, Color: colorAt(0)}}
	for _, z := range zones {
		if z.Position > 0 && z.Position < level {
			stops = append(stops, gradient.ColorStop{Position: z.Position / level, Color: z.Color})
		}
	}
	return &progressbar.GradientFill{Stops: append(stops, gradient.ColorStop{Position: 1, Color: colorAt(level)})}
}

// peakMarkers is the peak-hold line for a channel, none while the peak sits at
// the level (the line would only repeat the fill's edge).
func peakMarkers(ch source.Channel) []progressbar.ThresholdMarker {
	if ch.Peak-ch.Level < 0.01 {
		return nil
	}
	return []progressbar.ThresholdMarker{{Value: ch.Peak, Color: white}}
}

// contentRect is the panel's content area in world pixels.
func contentRect(ctx style.StyleContext) image.Rectangle {
	bridge := ctx.Layout(0)
	ox, oy := bridge.ContentOrigin()
	x, y := int(ox), int(oy)
	return image.Rect(x, y, x+bridge.AvailableContentWidth(), y+bridge.AvailableContentHeight())
}

// noServer is the view shown when no audio server can be reached: the
// message, in as few lines as the panel's width needs.
func noServer(ctx style.StyleContext) style.ViewData {
	m := ctx.DefaultMetrics()
	width := ctx.Layout(0).AvailableContentWidth()
	for _, lines := range [][]string{{"NO AUDIO SERVER"}, {"NO AUDIO", "SERVER"}, {"NO", "AUDIO"}} {
		fits := true
		for _, l := range lines {
			fits = fits && m.Fits(l, width)
		}
		if !fits {
			continue
		}
		specs := make([]style.RowSpec, len(lines))
		for i, l := range lines {
			specs[i] = style.RowSpec{Text: l, Font: m}
		}
		return style.ViewData{Text: ctx.LayoutRows(0, specs)}
	}
	return modekit.Message(ctx, "--")
}

// channelName labels channel i of n: "L" and "R" for a pair, none for one.
func channelName(i, n int) string {
	if n < 2 {
		return ""
	}
	return [...]string{"L", "R"}[i&1]
}
