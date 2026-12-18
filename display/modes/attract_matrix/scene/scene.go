// Package scene draws the matrix rain: columns of glyphs falling down the
// panel, each a bright lead with a fading green trail, the whole rain swelling
// from sparse to full and back over a 45-second cycle, with a "CYBERHUD"
// splash at its peak.
package scene

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"github.com/databeast/cyberhud/display/mathx"
	"github.com/databeast/cyberhud/display/modes/attract_matrix/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	fonts "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// Scene is the matrix scene, without its knobs and fonts; With binds them.
var Scene = kit.Scene{
	ID:      "matrix-rain",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.RGB(0xB4FFB4), Accent: kit.RGB(0x00FF46), Glow: kit.RGBA(0x00FF46, 0x60)},
}

// Fonts are the faces the rain draws with, resolved from the panel's font
// catalog by the style: the matrix-code face for the columns, with its glyph
// advance and row height, and a large face for the splash.
type Fonts struct {
	Rain         fonts.Face
	GlyphAdvance int
	RowHeight    int
	Splash       fonts.Face
}

// With is the scene drawing at the knobs p, in the faces f.
func With(p source.Policy, f Fonts) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { drawRain(c, p, f) }
	return sc
}

// The rain's intensity cycle: sparse and slow at its ends, full and fast at
// its midpoint.
const (
	cyclePeriod       = 45.0 // seconds
	cycleMinDensity   = 0.1
	cycleMinSpeed     = 0.3
	cycleMaxSpeed     = 1.5
	cycleMinTrailFrac = 0.25
	// mutationRate is how often a cell's glyph changes, per second.
	mutationRate = 10.0
)

// intensity is the cycle's intensity at t: an inverted parabola, 0 at the
// cycle's start and end and 1 at its midpoint.
func intensity(t float64) float64 {
	u := t/cyclePeriod - math.Floor(t/cyclePeriod)
	return 4*u - 4*u*u
}

// travel is how far the rain has fallen by t, in cells per unit of column
// speed: the integral of the cycle's speed factor, cycleMinSpeed at the ends
// rising to cycleMaxSpeed at the peak.
func travel(t float64) float64 {
	n := math.Floor(t / cyclePeriod)
	u := t/cyclePeriod - n
	return cycleMinSpeed*t + (cycleMaxSpeed-cycleMinSpeed)*cyclePeriod*(n*2/3+2*u*u-4.0/3*u*u*u)
}

// Hash keys of each column's values.
const (
	keySpeed = iota + 1
	keyPhase
)

// drawRain paints the rain at c.T.
//
// Columns switch on in a fixed order as the cycle's density rises past each
// one's share and off again as it falls; a column that is on from the start
// begins at a scattered point of its drop, and one that switches on later
// starts its drop from the top the moment it does. Each column falls at its
// own speed between min_speed and max_speed, scaled by the cycle. Glyphs
// belong to rows, not to drops: a drop lights the glyphs it passes, and each
// changes ten times a second.
func drawRain(c *kit.Canvas, p source.Policy, f Fonts) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		drawTiny(c, p)
		return
	}
	cols := 0
	if f.GlyphAdvance > 0 {
		cols = c.W / f.GlyphAdvance
	}
	vis := 0
	if f.RowHeight > 0 {
		vis = c.H / f.RowHeight
	}
	if cols == 0 || vis == 0 || f.Rain == nil {
		return
	}
	if p.ShowBackground && !c.Mono {
		background(c)
	}

	in := intensity(c.T)
	density := max(cycleMinDensity, cycleMinDensity+(p.Density-cycleMinDensity)*in)
	maxTrail := min(max(p.TrailLength, 4), vis)
	minTrail := float64(p.TrailLength) * cycleMinTrailFrac
	trail := min(max(int(minTrail+(float64(p.TrailLength)-minTrail)*in), 4), vis)
	colors := source.BuildColorArray(trail, c.Mono)
	wrap := float64(vis + maxTrail + 1)
	fell := travel(c.T)
	pool := source.CharacterPool()

	ranks := source.ColumnRanks(cols)
	for col := range cols {
		k := uint32(col)
		share := float64(ranks[col]+1) / float64(cols)
		if ranks[col] > 0 && density < share {
			continue
		}
		speed := p.MinSpeed + c.Rnd(k, keySpeed)*(p.MaxSpeed-p.MinSpeed)
		var offset float64
		if ranks[col] == 0 || share <= cycleMinDensity || p.Density <= cycleMinDensity {
			offset = c.Rnd(k, keyPhase)*float64(2*vis+1) + speed*fell
		} else {
			offset = speed * (fell - travel(switchedOn(c.T, (share-cycleMinDensity)/(p.Density-cycleMinDensity))))
		}
		offset = math.Mod(offset, wrap)
		if offset < 0 {
			offset += wrap
		}
		column(c, f, col, offset, vis, colors, pool)
	}

	if fade := source.SplashFade(in); fade < texteffect.Gone {
		st := texteffect.Blend
		if c.Mono {
			st = texteffect.Dissolve
		}
		if s := source.RenderSplash(c.W, c.H, fade, st, f.Splash); s != nil {
			draw.Draw(c.Fore, c.Fore.Rect, s.Image, image.Point{}, draw.Over)
		}
	}
}

// switchedOn is when, in the cycle at t, the intensity first rose to k: the
// moment a column needing that intensity switched on.
func switchedOn(t, k float64) float64 {
	start := math.Floor(t/cyclePeriod) * cyclePeriod
	return start + (1-math.Sqrt(1-mathx.Clamp(k, 0, 1)))/2*cyclePeriod
}

// column draws one column offset cells into its drop: the lead at the lowest
// lit row, the trail above it in the colours, sliding smoothly between rows.
func column(c *kit.Canvas, f Fonts, col int, offset float64, vis int, colors []color.RGBA, pool []rune) {
	front := int(offset)
	shift := int((offset - float64(front)) * float64(f.RowHeight))
	x := col * f.GlyphAdvance
	for i := range min(vis+1, len(colors)) {
		row := front - i
		y := row*f.RowHeight + shift
		if y < -f.RowHeight || y >= c.H {
			continue
		}
		fonts.DrawGlyph(c.Fore, f.Rain, glyph(c, col, row, pool), x, y, colors[i])
	}
}

// glyph is the glyph in column col, row row, now: it changes ten times a
// second, each cell on its own beat.
func glyph(c *kit.Canvas, col, row int, pool []rune) rune {
	cell := uint32(col)<<16 | uint32(row&0xFFFF)
	beat := uint32(math.Floor(c.T*mutationRate + c.Rnd(cell, 0x6C)))
	return pool[texteffect.Hash(c.Seed, cell, beat)%uint32(len(pool))]
}

// background is the faint green radial glow behind the rain on a colour panel.
func background(c *kit.Canvas) {
	bg := gradient.Render(gradient.Config{
		Style:  gradient.Radial,
		Bounds: image.Rect(0, 0, c.W, c.H),
		Stops: []gradient.ColorStop{
			{Position: 0.0, Color: color.RGBA{0, 20, 0, 255}},
			{Position: 1.0, Color: color.RGBA{0, 0, 0, 255}},
		},
	})
	if bg != nil {
		draw.Draw(c.Back, c.Back.Rect, bg.Image, image.Point{}, draw.Src)
	}
}

// drawTiny is the rain on a panel of a few pixels, where glyphs would wash
// it out: a handful of evenly spaced drops falling a pixel a frame with fading
// tails, and a crosshair dot sweeping the panel so the motion reads.
func drawTiny(c *kit.Canvas, p source.Policy) {
	w, h := c.W, c.H
	frame := uint64(c.T/frameTick) + 1
	columns := mathx.Clamp(w/4, 1, 4)
	tailLen := mathx.Clamp(p.TrailLength/8, 2, h)
	sweepX := int(frame % uint64(w))
	sweepY := int((frame / 2) % uint64(h))
	kit.Plot(c.Fore, sweepX, sweepY, kit.White)
	if sweepX > 0 {
		kit.Plot(c.Fore, sweepX-1, sweepY, kit.Gray(120))
	}
	spacing := w / columns
	for i := range columns {
		x := i*spacing + spacing/2
		head := int((frame + uint64(i)*uint64(h)/uint64(columns)) % uint64(h))
		for t := range tailLen {
			y := ((head-t)%h + h) % h
			kit.Plot(c.Fore, x, y, kit.Gray(uint8(max(255-t*190/tailLen, 24))))
		}
	}
}

// frameTick is the animation step, in seconds.
const frameTick = 0.033
