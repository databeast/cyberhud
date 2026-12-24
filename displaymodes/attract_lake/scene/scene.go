// Package scene draws rain on a lake at night: each drop sends out a ring, and
// the rings bend the neon sign reflections lying on the water.
package scene

import (
	"math"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_lake/source"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Scene is the lake scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID: "lake-rain",
	Palette: kit.Palette{
		BG: kit.RGB(0x05030F), Dim: kit.RGB(0x2A1448), Mid: kit.RGB(0x9B5CFF),
		Hi: kit.RGB(0xFFD9F2), Accent: kit.RGB(0xFF2A9D), Warn: kit.RGB(0xFF7A1A),
		Glow: kit.RGBA(0xFF2A9D, 0x40),
	},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

// draw paints the lake at c.T. Every drop alive at that moment adds a ring to
// a field of water slope. A colour panel reflects the neon signs in that
// water: each pixel shows the reflection where the slope sends the eye. Every
// other panel has no reflection to bend, and shows the rings alone, as bright
// crests on black.
func draw(c *kit.Canvas, p source.Policy) {
	short := float64(min(c.W, c.H))
	rate := source.Rate(p.Intensity) * panelFactor(c.W, c.H)
	f := newField(c.W, c.H)
	for _, d := range source.ActiveDrops(c.Seed, c.T, rate) {
		f.ripple(d, short)
	}
	if !c.Mono && c.Depth == panelcap.DepthColor {
		reflect(c, f, short)
		return
	}
	kit.Fill(c.Back, c.Back.Rect, kit.Black)
	crests(c, f)
}

// panelFactor scales the rain to the panel: a few pixels take a thin shower, a
// big panel a heavier one, so the rings stay as busy as they look on a mid-size
// panel.
func panelFactor(w, h int) float64 {
	return math.Max(0.4, math.Min(1.5, math.Sqrt(float64(w*h))/200))
}
