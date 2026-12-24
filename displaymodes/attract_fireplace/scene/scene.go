// Package scene draws the fireplace: a field of flames as a pure function of
// time, from layered noise that rises, warped by a second noise field so the
// tongues curl and lick, shaped by a flame profile and colored by a heat ramp.
package scene

import (
	"image/color"
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/source"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Scene is the fireplace's scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "fireplace-frame",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFF8000, 0x60)},
}

// Still is the T of a slow panel's still: the fire at its peak under the
// default cycle.
const Still = 9.0

// startPhase is how far through its cycle the fire is at T=0, so a fresh
// start is already burning well and builds to the peak.
const startPhase = 0.4

// With is the scene drawing at the knobs p, with heat cells of cell pixels.
// The scene's T is already at the speed knob's pace (the region clock).
func With(p source.Policy, cell int) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p, max(1, cell)) }
	return sc
}

// draw paints the flames at c.T. Heat is evaluated once per cell and the
// cell painted as a block.
func draw(c *kit.Canvas, p source.Policy, cell int) {
	w, h := c.W, c.H
	t := c.T
	lvl := stage(t+startPhase*p.Cycle, p.Cycle) * p.Intensity
	for y := 0; y < h; y += cell {
		for x := 0; x < w; x += cell {
			hx := float64(x) + float64(cell)/2
			hy := float64(y) + float64(cell)/2
			heat := heatAt(hx, hy, w, h, t, lvl, c.Seed)
			col := shade(c, heat, x/cell, y/cell)
			kit.Fill(c.Back, rect(x, y, cell), col)
		}
	}
}

// shade is the color of heat v at cell (cx, cy) on the canvas's panel: the
// heat ramp on a color panel, the ramp's luminance on a grayscale one, and on
// a 1-bit panel white or black by an ordered dither, so the heat reads as the
// density of lit cells.
func shade(c *kit.Canvas, v float64, cx, cy int) color.RGBA {
	if c.Mono {
		if v > (float64(bayer8[cy&7][cx&7])+0.5)/64 {
			return kit.White
		}
		return kit.Black
	}
	col := ramp(v)
	if c.Depth == panelcap.DepthColor || c.Depth == 0 {
		return col
	}
	l := uint8(0.299*float64(col.R) + 0.587*float64(col.G) + 0.114*float64(col.B))
	return color.RGBA{l, l, l, 255}
}

// bayer8 is the 8x8 ordered-dither threshold matrix, 0..63.
var bayer8 = [8][8]uint8{
	{0, 32, 8, 40, 2, 34, 10, 42},
	{48, 16, 56, 24, 50, 18, 58, 26},
	{12, 44, 4, 36, 14, 46, 6, 38},
	{60, 28, 52, 20, 62, 30, 54, 22},
	{3, 35, 11, 43, 1, 33, 9, 41},
	{51, 19, 59, 27, 49, 17, 57, 25},
	{15, 47, 7, 39, 13, 45, 5, 37},
	{63, 31, 55, 23, 61, 29, 53, 21},
}

// stage is how built-up the fire is at time t, 0 (embers) to 1 (roaring). It
// starts at embers and peaks mid-cycle.
func stage(t, cycle float64) float64 {
	if cycle <= 0 {
		return 1
	}
	return 0.5 + 0.5*math.Sin(2*math.Pi*t/cycle-math.Pi/2)
}

// heatAt is the heat, 0..1, of the point (x, y) of a w by h panel.
func heatAt(x, y float64, w, h int, t, lvl float64, seed uint32) float64 {
	// Coordinates in panel heights: py runs 0 at the bottom to 1 at the top,
	// ex -1 to 1 across the width.
	fh := float64(h)
	halfW := float64(w) / (2 * fh)
	px := (x - float64(w)/2) / fh
	py := (fh - y) / fh
	ex := px / halfW

	// Warp the sample position sideways with a slower noise field; the higher
	// up, the more the flame sways and curls.
	warp := fbm(px*2.2, py*2.2-t*0.35, t*0.25, seed+1, 4) - 0.5
	pxw := px + warp*0.5*(0.2+py)

	// Rising turbulence: finer octaves rise faster.
	n := flow(pxw*3.4, py*2.8, t, seed)

	// Flame profile: a gently wandering height across the width, tallest at
	// the middle, scaled by how built-up the fire is.
	wander := fbm(px*1.6, 0, t*0.3, seed+2, 3) - 0.5
	prof := 0.62 + 0.38*(1-ex*ex) + wander*0.5
	hcap := (0.12 + 0.8*lvl) * prof
	if hcap < 0.04 {
		hcap = 0.04
	}
	base := 1 - py/hcap

	heat := base*1.2 + (n-0.5)*0.95
	if heat < 0 {
		return 0
	}
	if heat > 1 {
		heat = 1
	}
	return math.Pow(heat, 1.15)
}

// flow is rising fractal noise: each octave scrolls up faster than the last
// and sways a little, so the field boils rather than slides.
func flow(x, y, t float64, seed uint32) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	freq := 1.0
	for i := 0; i < 5; i++ {
		rise := t * (1.1 + 0.55*float64(i))
		sway := math.Sin(t*0.9+float64(i)*1.7) * 0.25
		sum += amp * noise(x*freq+float64(i)*17.3+sway*freq, y*freq-rise, seed+uint32(i)*131)
		norm += amp
		amp *= 0.5
		freq *= 2.03
	}
	return sum / norm
}

// fbm is fractal noise of oct octaves, with z drifting each octave.
func fbm(x, y, z float64, seed uint32, oct int) float64 {
	sum, amp, norm := 0.0, 0.5, 0.0
	freq := 1.0
	for i := 0; i < oct; i++ {
		sum += amp * noise(x*freq+z*float64(i+1), y*freq+float64(i)*9.1, seed+uint32(i)*977)
		norm += amp
		amp *= 0.5
		freq *= 2.01
	}
	return sum / norm
}

// noise is smooth value noise in [0, 1).
func noise(x, y float64, seed uint32) float64 {
	x0, y0 := math.Floor(x), math.Floor(y)
	fx, fy := x-x0, y-y0
	ix, iy := int32(x0), int32(y0)
	u, v := quintic(fx), quintic(fy)
	a := lattice(ix, iy, seed)
	b := lattice(ix+1, iy, seed)
	c := lattice(ix, iy+1, seed)
	d := lattice(ix+1, iy+1, seed)
	return a + (b-a)*u + (c-a)*v + (a-b-c+d)*u*v
}

func quintic(t float64) float64 { return t * t * t * (t*(t*6-15) + 10) }

// lattice is a deterministic value in [0, 1) at an integer point.
func lattice(ix, iy int32, seed uint32) float64 {
	h := uint32(ix)*374761393 + uint32(iy)*668265263 + seed*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xFFFFFF) / float64(0x1000000)
}

// stops is the heat ramp, cold to white-hot.
var stops = []struct {
	at      float64
	r, g, b float64
}{
	{0.00, 0, 0, 0},
	{0.12, 40, 4, 0},
	{0.30, 150, 22, 0},
	{0.50, 235, 70, 0},
	{0.70, 255, 140, 8},
	{0.88, 255, 210, 70},
	{1.00, 255, 250, 200},
}

// ramp is the color of heat v (0..1).
func ramp(v float64) color.RGBA {
	if v <= 0 {
		return color.RGBA{0, 0, 0, 255}
	}
	for i := 1; i < len(stops); i++ {
		if v <= stops[i].at {
			a, b := stops[i-1], stops[i]
			f := (v - a.at) / (b.at - a.at)
			return color.RGBA{
				uint8(a.r + (b.r-a.r)*f),
				uint8(a.g + (b.g-a.g)*f),
				uint8(a.b + (b.b-a.b)*f),
				255,
			}
		}
	}
	return color.RGBA{255, 250, 200, 255}
}
