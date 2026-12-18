// Package scene draws the waveform: oscilloscope traces of a live signal from
// an unknown source, with phosphor persistence.
//
// The trace must read as a live signal, never visibly repeating within a frame
// or across time. A single sine tiled across the panel fails at once: the eye
// sees the pattern and "something out there" collapses into "a computer drew a
// wave". So each trace is a sum of sine partials at mutually irrational
// frequency ratios, which is quasi-periodic: its true period is astronomically
// long. Each partial drifts in phase at its own slow rate, and a wandering
// envelope with sparse bursts gives the signal surges, lulls and the odd jolt.
package scene

import (
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/mathx"
	"github.com/databeast/cyberhud/display/modes/attract_waveform/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/raster"
)

// Scene is the waveform scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "waveform-traces",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.RGB(0x33FF66), Glow: kit.RGBA(0x33FF66, 0x60)},
}

// Still is the scene time of a slow panel's still.
const Still = 1.37

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

const (
	// ghosts is how many past sweeps make up the phosphor trail.
	ghosts = 12
	// fadeFloor is the charge below which a past sweep no longer shows.
	fadeFloor = 0.02
)

func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.Persistence = min(p.Persistence, 0.25)
		p.Amplitude = min(p.Amplitude, 0.65)
	}
	if c.At.IsZero() {
		drawStill(c, p)
		return
	}
	drawLive(c, p)
}

// geometry is the sweep's layout on the panel.
type geometry struct {
	vertical      bool
	sweep, ampLen int
	baseFreq      float64
	baseAmplitude float64
	traces        int
}

func layout(c *kit.Canvas, p source.Policy, minTraces, maxTraces int) geometry {
	g := geometry{vertical: vertical(p.Direction, c.W, c.H), sweep: c.W, ampLen: c.H}
	if g.vertical {
		g.sweep, g.ampLen = c.H, c.W
	}
	g.baseFreq = 0.8 + 0.6*mathx.Clamp(p.Density, 0, 1)
	g.baseAmplitude = mathx.Clamp(p.Amplitude, 0, 1) * float64(g.ampLen) / 2 * 0.92
	g.traces = min(max(p.Traces, minTraces), maxTraces)
	return g
}

// point is the trace's pixel at sweep step s and time t.
func (g geometry) point(sp partials, seed float64, s int, t float64) (int, int) {
	u := float64(s) / float64(max(g.sweep-1, 1))
	v := sp.sample(u, t) * envelope(u, t, seed)
	a := min(max(int(math.Round(float64(g.ampLen-1)/2+v*g.baseAmplitude)), 0), g.ampLen-1)
	if g.vertical {
		return a, s
	}
	return s, a
}

// drawLive draws the traces at c.T with their phosphor trail: the sweeps of
// the moments just past, each fainter by the phosphor's decay over that time.
// Persistence sets the decay per frame tick, from a short comet (0.55) to a
// long lingering ghost (0.92). The live sweep blooms; the beam's head, which
// travels along the sweep, is brightest.
func drawLive(c *kit.Canvas, p source.Policy) {
	g := layout(c, p, 2, 4)
	decay := 0.55 + 0.37*mathx.Clamp((p.Persistence-0.1)/0.9, 0, 1)
	// The trail spans the time over which the phosphor fades out.
	span := math.Log(fadeFloor) / math.Log(decay) * FrameTick
	thick := 2
	if g.ampLen < 96 {
		thick = 1
	}
	buf := newCharge(c.W, c.H)
	for k := ghosts - 1; k >= 0; k-- {
		ago := span * float64(k) / ghosts
		t := c.T - ago
		weight := math.Pow(decay, ago/FrameTick)
		for tr := range g.traces {
			sweepTrace(buf, g, tr, t, weight, thick, k == 0, c.Mono)
		}
	}
	buf.compose(c)
}

// FrameTick is the phosphor's decay step, in seconds: the animation frame.
const FrameTick = float64(kit.FrameTick) / float64(time.Second)

// sweepTrace deposits trace tr at time t, at weight, into buf.
func sweepTrace(buf *charge, g geometry, tr int, t, weight float64, thick int, bloom, mono bool) {
	ft := float64(tr)
	seed := 0.73*ft + 0.19
	sp := buildPartials(tr, g.baseFreq)
	cr, cg, cb := 1.0, 1.0, 1.0
	if !mono {
		cr, cg, cb = traceColor(tr, t)
	}
	headU := math.Mod(t*0.45+ft*0.27, 1)
	if headU < 0 {
		headU++
	}
	px, py := -1, -1
	for s := 0; s < g.sweep; s++ {
		x, y := g.point(sp, seed, s, t)
		dist := math.Abs(float64(s)/float64(max(g.sweep-1, 1)) - headU)
		if dist > 0.5 {
			dist = 1 - dist
		}
		glow := (0.32 + 0.5*math.Exp(-(dist*dist)/(2*0.08*0.08))) * weight
		dab := func(x, y int) bool {
			buf.dab(x, y, cr, cg, cb, glow, thick, bloom)
			return true
		}
		if px >= 0 {
			raster.Walk(px, py, x, y, dab)
		} else {
			dab(x, y)
		}
		px, py = x, y
	}
}

// drawStill draws a slow panel's frozen frame: one moment of the signal as
// crisp, bold traces with no trail (a slow panel cannot show one), in their
// phosphor colours on a colour panel and white elsewhere.
func drawStill(c *kit.Canvas, p source.Policy) {
	g := layout(c, p, 1, 3)
	thick := 4
	switch {
	case c.W < 96 || c.H < 64:
		thick = 1
	case c.W < 128 || c.H < 96:
		thick = 2
	case c.W < 300 || c.H < 200:
		thick = 3
	}
	for tr := range g.traces {
		ink := kit.White
		if !c.Mono && c.Depth == colorDepth {
			r, gg, b := traceColor(tr, c.T)
			ink = color.RGBA{sharedcolor.Byte(r), sharedcolor.Byte(gg), sharedcolor.Byte(b), 255}
		}
		seed := 0.73*float64(tr) + 0.19
		sp := buildPartials(tr, g.baseFreq)
		px, py := -1, -1
		for s := 0; s < g.sweep; s++ {
			x, y := g.point(sp, seed, s, c.T)
			dot := func(x, y int) bool {
				r := thick / 2
				for dy := -r; dy <= r; dy++ {
					for dx := -r; dx <= r; dx++ {
						kit.Plot(c.Fore, x+dx, y+dy, ink)
					}
				}
				return true
			}
			if px >= 0 {
				raster.Walk(px, py, x, y, dot)
			} else {
				dot(x, y)
			}
			px, py = x, y
		}
	}
}

// charge is the phosphor's charge per pixel and channel, saturating at 1.
type charge struct {
	w, h    int
	r, g, b []float64
}

func newCharge(w, h int) *charge {
	n := w * h
	return &charge{w: w, h: h, r: make([]float64, n), g: make([]float64, n), b: make([]float64, n)}
}

func (q *charge) add(x, y int, cr, cg, cb, v float64) {
	if x < 0 || x >= q.w || y < 0 || y >= q.h {
		return
	}
	i := y*q.w + x
	q.r[i] = math.Min(1, q.r[i]+cr*v)
	q.g[i] = math.Min(1, q.g[i]+cg*v)
	q.b[i] = math.Min(1, q.b[i]+cb*v)
}

// dab lays down a spot of charge: a solid core thick pixels across, and with
// bloom a soft Gaussian halo three pixels past it, dimmer than the core, so
// the beam reads as a lit CRT trace rather than a hard vector line.
func (q *charge) dab(x, y int, cr, cg, cb, v float64, thick int, bloom bool) {
	core := max(thick, 1) / 2
	if !bloom {
		for dy := -core; dy <= core; dy++ {
			for dx := -core; dx <= core; dx++ {
				q.add(x+dx, y+dy, cr, cg, cb, v)
			}
		}
		return
	}
	halo := core + 3
	twoSigmaSq := 2 * (float64(core) + 1.6) * (float64(core) + 1.6)
	for dy := -halo; dy <= halo; dy++ {
		for dx := -halo; dx <= halo; dx++ {
			dd := float64(dx*dx + dy*dy)
			f := 1.0
			if dd > float64(core*core) {
				f = 0.5 * math.Exp(-dd/twoSigmaSq)
			}
			if f >= 0.02 {
				q.add(x+dx, y+dy, cr, cg, cb, v*f)
			}
		}
	}
}

// compose writes the charge onto the canvas's glowing layer: each pixel its
// charge, as opaque as its brightest channel, so over the black backdrop it is
// exactly the charge.
func (q *charge) compose(c *kit.Canvas) {
	for y := 0; y < q.h; y++ {
		for x := 0; x < q.w; x++ {
			i := y*q.w + x
			r, g, b := q.r[i], q.g[i], q.b[i]
			a := math.Max(r, math.Max(g, b))
			if a == 0 {
				continue
			}
			o := c.Fore.PixOffset(x, y)
			c.Fore.Pix[o] = uint8(r * 255)
			c.Fore.Pix[o+1] = uint8(g * 255)
			c.Fore.Pix[o+2] = uint8(b * 255)
			c.Fore.Pix[o+3] = uint8(a * 255)
		}
	}
}
