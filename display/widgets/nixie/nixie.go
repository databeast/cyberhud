// Package nixie renders a nixie tube: a glass tube holding a stack of ten wire
// cathodes, one per figure, of which only the selected one glows. Unlit
// cathodes stay faintly visible behind it, as they do in the real thing.
//
// Render is a pure function of its config and the figure to show. It keeps no
// state and reads no clock. A real tube swaps figures by one cathode fading
// out as the next lights, so a figure carries the figure it is changing to and
// how far along that change is; the caller supplies both each frame.
//
// The tubes are vector drawn and need a colour panel with room to draw them
// (about 24 px wide and up).
package nixie

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/ggrender"
)

// Figure is what a tube shows: a digit 0 to 9, or Blank for no cathode lit.
type Figure int8

// Blank lights no cathode.
const Blank Figure = -1

// valid reports whether f names a cathode.
func (f Figure) valid() bool { return f >= 0 && f <= 9 }

// Glow is the orange of an ionised neon cathode.
var Glow = color.RGBA{R: 0xFF, G: 0x7A, B: 0x1A, A: 0xFF}

// Reading is a tube's state for one frame: the figure lit and, while the tube
// is changing, the figure it is changing to.
type Reading struct {
	Figure Figure
	// Next is the figure lit once the change completes. It is ignored while
	// Mix is zero.
	Next Figure
	// Mix is the progress of the change from Figure to Next, 0 to 1.
	Mix float64
}

// Finish is how a tube is drawn.
type Finish uint8

const (
	// Glowing draws the glass, the unlit cathodes and a haloed lit figure,
	// with a fade between figures. It needs a panel with shades to spare.
	Glowing Finish = iota
	// Flat draws a hard-edged outline and a solid figure, with no glow, no
	// unlit cathodes and no fade (a tube holds its figure until the change
	// is half done, then shows the next). It is for 1-bit, slow and
	// few-colour panels, where shading dithers into noise.
	Flat
)

// Config configures one tube or separator.
type Config struct {
	// Bounds is the pixel region the tube occupies. A tube is drawn for a
	// bounds about twice as tall as wide.
	Bounds image.Rectangle
	// Glow is the lit colour (zero value means the package's Glow).
	Glow color.RGBA
	// Finish selects how the tube is drawn.
	Finish Finish
}

func (cfg Config) glow() color.RGBA {
	if cfg.Glow == (color.RGBA{}) {
		return Glow
	}
	return cfg.Glow
}

// mixSteps is how many distinct crossfade levels are drawn between two
// figures. Quantising the mix lets the rendered tubes be reused across frames.
const mixSteps = 8

// Render draws one tube showing r.
func Render(cfg Config, r Reading) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < minWidth || h < minHeight {
		return nil
	}
	if cfg.Finish == Flat {
		f := r.Figure
		if clamp01(r.Mix) >= 0.5 {
			f = r.Next
		}
		key := cacheKey{kind: flatTubeKind, w: w, h: h, glow: cfg.glow(), from: f}
		img := cached(key, func() *image.RGBA { return drawFlatTube(w, h, cfg.glow(), f) })
		return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "nixie"}
	}
	steps := int(math.Round(clamp01(r.Mix) * mixSteps))
	if r.Next == r.Figure {
		// A cathode that stays lit does not fade.
		steps = 0
	}
	key := cacheKey{kind: tubeKind, w: w, h: h, glow: cfg.glow(), from: r.Figure, to: r.Next, steps: steps}
	if steps == 0 {
		key.to = Blank
	}
	img := cached(key, func() *image.RGBA {
		return drawTube(w, h, cfg.glow(), r.Figure, r.Next, float64(steps)/mixSteps)
	})
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "nixie"}
}

// RenderSeparator draws the pair of neon dots between two groups of tubes. The
// bounds should be as tall as the tubes beside it. A separator that is not lit
// leaves its dots dark.
func RenderSeparator(cfg Config, lit bool) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < minHeight {
		return nil
	}
	flat := cfg.Finish == Flat
	key := cacheKey{kind: separatorKind, w: w, h: h, glow: cfg.glow(), lit: lit, flat: flat}
	img := cached(key, func() *image.RGBA { return drawSeparator(w, h, cfg.glow(), lit, flat) })
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "nixie-separator"}
}

const (
	minWidth  = 12
	minHeight = 24

	// supersample is the canvas oversampling that keeps the thin cathode wires
	// smooth.
	supersample = 3
)

// Where the figures sit in the tube, as fractions of its size.
const (
	figureWidth   = 0.56
	figureHeight  = 0.50
	figureCenterY = 0.46
)

// rgba is c at opacity a, as the straight-alpha colour gg expects.
func rgba(c color.RGBA, a float64) color.NRGBA {
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(math.Round(255 * clamp01(a)))}
}

// premul is c at opacity a, as the premultiplied colour the ggrender fills take.
func premul(c color.RGBA, a float64) color.RGBA {
	a = clamp01(a)
	return color.RGBA{
		R: uint8(math.Round(float64(c.R) * a)),
		G: uint8(math.Round(float64(c.G) * a)),
		B: uint8(math.Round(float64(c.B) * a)),
		A: uint8(math.Round(255 * a)),
	}
}

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }

// drawTube draws the glass, the base, the unlit cathodes and the lit figure(s).
func drawTube(w, h int, glow color.RGBA, from, to Figure, mix float64) *image.RGBA {
	fw, fh := float64(w), float64(h)
	c := ggrender.NewCanvas(w, h, ggrender.Supersample(supersample))

	// Base: the dark metal collar the pins come out of.
	c.FillRoundedRect(fw*0.14, fh*0.86, fw*0.72, fh*0.14, fw*0.08, color.RGBA{R: 0x3A, G: 0x2B, B: 0x22, A: 0xFF})
	c.FillRect(fw*0.14, fh*0.9, fw*0.72, fh*0.025, color.RGBA{R: 0x1A, G: 0x12, B: 0x0E, A: 0xFF})

	// Glass: a pale rim, then the near-black inside.
	radius := fw * 0.46
	c.FillRoundedRect(0, 0, fw, fh*0.93, radius, color.RGBA{R: 0x5C, G: 0x46, B: 0x3A, A: 0xFF})
	rim := math.Max(1, fw*0.035)
	c.FillRoundedRect(rim, rim, fw-2*rim, fh*0.93-2*rim, radius-rim, color.RGBA{R: 0x0D, G: 0x08, B: 0x06, A: 0xFF})

	wFrom, wTo := 1-mix, mix

	// Ambient glow: ionised gas lights the whole tube, in step with the
	// cathodes that are lit.
	glowAmount := 0.0
	if from.valid() {
		glowAmount += wFrom
	}
	if to.valid() {
		glowAmount += wTo
	}
	glowAmount = clamp01(glowAmount)
	cx, cy := fw/2, fh*figureCenterY
	for _, l := range []struct{ r, a float64 }{{0.42, 0.035}, {0.32, 0.05}, {0.22, 0.07}} {
		c.FillCircle(cx, cy, fw*l.r*1.1, premul(glow, l.a*glowAmount))
	}

	box := figureBox{x: cx - fw*figureWidth/2, y: cy - fh*figureHeight/2, w: fw * figureWidth, h: fh * figureHeight}

	// Every cathode, unlit: thin metal wire behind the glowing one.
	wire := math.Max(0.8, fw*0.026)
	for f := Figure(0); f <= 9; f++ {
		c.StrokeSegments(box.segments(cathodes[f]), wire, rgba(color.RGBA{R: 0xB0, G: 0x90, B: 0x78}, 0.17))
	}

	// The lit cathodes, glowing: halo, body, then the hot core.
	if from.valid() && wFrom > 0 {
		drawLit(c, box, from, glow, wFrom, fw)
	}
	if to.valid() && wTo > 0 {
		drawLit(c, box, to, glow, wTo, fw)
	}

	// Glass catches a streak of light down its left side.
	c.FillRoundedRect(fw*0.13, fh*0.1, fw*0.055, fh*0.38, fw*0.03, premul(color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}, 0.09))
	return c.Downsample()
}

// drawLit strokes one glowing cathode at the given strength.
func drawLit(c *ggrender.Canvas, box figureBox, f Figure, glow color.RGBA, strength, tubeW float64) {
	segs := box.segments(cathodes[f])
	for _, l := range []struct{ width, alpha float64 }{{0.15, 0.06}, {0.10, 0.12}, {0.065, 0.28}} {
		c.StrokeSegments(segs, math.Max(2, tubeW*l.width), rgba(glow, l.alpha*strength))
	}
	c.StrokeSegments(segs, math.Max(1.2, tubeW*0.04), rgba(glow, 0.95*strength))
	hot := color.RGBA{R: 0xFF, G: 0xE6, B: 0xB0, A: 0xFF}
	c.StrokeSegments(segs, math.Max(0.6, tubeW*0.016), rgba(hot, 0.85*strength))
}

// drawFlatTube draws the Flat finish: an outlined tube with its base and the
// lit figure as a solid, thick stroke. No cathode is drawn for Blank.
func drawFlatTube(w, h int, fg color.RGBA, f Figure) *image.RGBA {
	fw, fh := float64(w), float64(h)
	c := ggrender.NewCanvas(w, h, ggrender.Supersample(supersample))
	solid := color.RGBA{R: fg.R, G: fg.G, B: fg.B, A: 0xFF}
	black := color.RGBA{A: 0xFF}

	ring := math.Max(1.5, fw*0.07)
	radius := fw * 0.46
	c.FillRoundedRect(0, 0, fw, fh*0.92, radius, solid)
	c.FillRoundedRect(ring, ring, fw-2*ring, fh*0.92-2*ring, math.Max(0, radius-ring), black)
	c.FillRect(fw*0.2, fh*0.92, fw*0.6, fh*0.08, solid)

	if f.valid() {
		cx, cy := fw/2, fh*figureCenterY
		box := figureBox{x: cx - fw*figureWidth/2, y: cy - fh*figureHeight/2, w: fw * figureWidth, h: fh * figureHeight}
		c.StrokeSegments(box.segments(cathodes[f]), math.Max(2, fw*0.1), rgba(solid, 1))
	}
	return c.Downsample()
}

// drawSeparator draws the two neon dots, level with the figures' band. The
// flat finish draws them as solid dots, and nothing when unlit.
func drawSeparator(w, h int, glow color.RGBA, lit, flat bool) *image.RGBA {
	fw, fh := float64(w), float64(h)
	c := ggrender.NewCanvas(w, h, ggrender.Supersample(supersample))
	r := math.Max(1.5, fh*0.028)
	cx := fw / 2
	band := fh * figureHeight
	for _, cy := range []float64{fh*figureCenterY - band*0.24, fh*figureCenterY + band*0.24} {
		if flat {
			if lit {
				c.FillCircle(cx, cy, math.Max(r, 1.5), color.RGBA{R: glow.R, G: glow.G, B: glow.B, A: 0xFF})
			}
			continue
		}
		if !lit {
			c.FillCircle(cx, cy, r, premul(color.RGBA{R: 0xB0, G: 0x90, B: 0x78, A: 0xFF}, 0.12))
			continue
		}
		for _, l := range []struct{ r, a float64 }{{3.2, 0.05}, {2.3, 0.09}, {1.6, 0.2}} {
			c.FillCircle(cx, cy, r*l.r, premul(glow, l.a))
		}
		c.FillCircle(cx, cy, r, premul(glow, 1))
		c.FillCircle(cx, cy, r*0.5, premul(color.RGBA{R: 0xFF, G: 0xE6, B: 0xB0, A: 0xFF}, 0.9))
	}
	return c.Downsample()
}

// figureBox maps the unit square cathodes are defined in onto the tube.
type figureBox struct{ x, y, w, h float64 }

// segments converts polylines in the unit square into canvas segments.
func (b figureBox) segments(lines [][]point) []ggrender.Segment {
	var out []ggrender.Segment
	for _, line := range lines {
		for i := 1; i < len(line); i++ {
			out = append(out, ggrender.Segment{A: b.at(line[i-1]), B: b.at(line[i])})
		}
	}
	return out
}

func (b figureBox) at(p point) ggrender.Point {
	return ggrender.Point{X: b.x + p.x*b.w, Y: b.y + p.y*b.h}
}

// cacheKey identifies a rendered tube or separator. A tube with no change in
// progress renders the same for every frame it is held, so most frames of a
// second reuse the image drawn for the first.
type cacheKey struct {
	kind     int
	w, h     int
	glow     color.RGBA
	from, to Figure
	steps    int
	lit      bool
	flat     bool
}

const (
	tubeKind = iota
	flatTubeKind
	separatorKind
)

// maxCached bounds the cache. A face needs a few dozen distinct tubes; when
// the panel is reconfigured to other sizes the old ones are dropped.
const maxCached = 256

var (
	cacheMu sync.Mutex
	cache   = map[cacheKey]*image.RGBA{}
)

func cached(key cacheKey, draw func() *image.RGBA) *image.RGBA {
	cacheMu.Lock()
	if img, ok := cache[key]; ok {
		cacheMu.Unlock()
		return img
	}
	cacheMu.Unlock()

	img := draw()

	cacheMu.Lock()
	defer cacheMu.Unlock()
	if len(cache) >= maxCached {
		clear(cache)
	}
	cache[key] = img
	return img
}
