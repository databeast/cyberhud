// Package scene draws popsquares: a supercomputer idling.
//
// A full-bleed grid of flat colour cells, the banks of the machine, sits at a
// calm base colour while a sparse, unhurried scatter of cells pulses brighter
// and eases back. The observer knows nothing of what the machine is doing;
// they just see it is alive and at rest. The whole craft is restraint: there
// is always something lit, but never a frenzy.
//
// Two properties carry the vibe. Coherence: the base field is a slow,
// low-amplitude gradient, so neighbours are related, one system rather than
// confetti. Non-repetition: each cell's pulse is driven by a per-cell hash and
// two incommensurate periods, so the twinkle never falls into a pattern.
package scene

import (
	"image"
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/mathx"
	"github.com/databeast/cyberhud/display/modes/attract_popsquares/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Scene is the popsquares scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "popsquares-frame",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.RGB(0x2E5BFF), Glow: kit.RGBA(0x5C7CFF, 0x60)},
}

// Still is the scene time of a slow panel's still, chosen to show a handful
// of cells lit.
const Still = 2.3

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

// draw paints the grid at c.T onto the backdrop. A panel of a few pixels is
// kept calm: fewer pops on coarser cells.
func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.PopRate = min(p.PopRate, 0.3)
		p.GridScale = max(p.GridScale, 1.0)
	}
	cs := cellSize(p.GridScale, c.W, c.H)
	cols := (c.W + cs - 1) / cs
	rows := (c.H + cs - 1) / cs
	for gy := 0; gy < rows; gy++ {
		for gx := 0; gx < cols; gx++ {
			col := cellColor(gx, gy, cols, rows, c.T, p, c.Mono)
			kit.Fill(c.Back, image.Rect(gx*cs, gy*cs, gx*cs+cs, gy*cs+cs), col)
		}
	}
}

// cellSize is the pixel size of a grid cell: about 1/16 of the short edge so
// a default panel shows a readable bank of squares, divided by GridScale, and
// never under 4 pixels or over the whole panel.
func cellSize(gridScale float64, w, h int) int {
	short := min(w, h)
	cs := int(math.Round(float64(short) / 16.0 / gridScale))
	return min(max(cs, 4), short)
}

// cellColor is one cell's colour: a calm base from a slow drifting gradient,
// brightened by that cell's current pulse.
func cellColor(gx, gy, cols, rows int, t float64, p source.Policy, mono bool) color.RGBA {
	ux, uy := 0.0, 0.0
	if cols > 1 {
		ux = float64(gx) / float64(cols-1)
	}
	if rows > 1 {
		uy = float64(gy) / float64(rows-1)
	}

	// The base field: a slow two-wave swell travelling across the panel, so
	// the grid breathes as one system.
	grad := 0.5 + 0.5*math.Sin(ux*1.7+uy*1.3+t*0.15)
	grad2 := 0.5 + 0.5*math.Sin(uy*2.1-ux*0.9-t*0.11)
	wave := 0.5*grad + 0.5*grad2

	// A stable per-cell jitter keeps neighbours apart even at the swell's crest
	// or trough, and the swell is damped to a band, so it rides as variance
	// rather than washing the whole grid flat.
	cellJitter := cellHash(gx*2+1, gy*2+1) - 0.5
	field := mathx.Clamp(0.5+0.35*(wave-0.5)+0.30*cellJitter, 0, 1)

	// The pulse: each cell has its own phase, and two incommensurate periods
	// multiplied give a sparse "on" window. Only the upper band lights, so most
	// cells rest and a few glow; PopRate widens the band. Smoothstep eases a
	// cell into its glow and back rather than snapping.
	phase := cellHash(gx, gy) * 2.0 * math.Pi
	pulseRaw := math.Sin(t*0.9*popIrrA+phase) * math.Sin(t*0.31*popIrrB+phase*1.7)
	threshold := 1.0 - 0.9*p.PopRate
	pulse := 0.0
	if pulseRaw > threshold {
		pulse = (pulseRaw - threshold) / (1.0 - threshold)
		pulse = pulse * pulse * (3.0 - 2.0*pulse)
	}

	if mono {
		// Base cells sit at a low grey; pulses ease toward white.
		base := 0.12 + 0.16*field
		v := uint8(mathx.Clamp(base+(1.0-base)*pulse, 0, 1) * 255)
		return color.RGBA{v, v, v, 255}
	}

	// Colour: a cobalt field, the signature look. The hue stays near cobalt
	// with a hair of drift, so the grid is cohesive, never a rainbow; Warmth
	// nudges it toward blue-violet. A pulse lifts a cell toward a bright,
	// lightly desaturated blue: a swell, never a white spike.
	hue := 0.62 - 0.03*field + 0.04*p.Warmth
	baseVal := 0.50 + 0.22*field
	val := baseVal + (0.95-baseVal)*pulse
	sat := 0.95 - 0.35*pulse
	r, g, b := sharedcolor.HSVBytes(hue, mathx.Clamp(sat, 0, 1), mathx.Clamp(val, 0, 1))
	return color.RGBA{r, g, b, 255}
}

// popIrr* are incommensurate multipliers, so the two pulse oscillators never
// share a short common period.
const (
	popIrrA = 1.0
	popIrrB = 1.6180339887 // golden ratio
)

// cellHash maps a cell to a stable pseudo-random value in [0,1): the same
// every frame, scattered enough that neighbours pulse independently.
func cellHash(gx, gy int) float64 {
	h := uint32(gx)*73856093 ^ uint32(gy)*19349663
	h ^= h >> 13
	h *= 0x85ebca6b
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0x1000000)
}
