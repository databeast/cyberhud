// Package scene draws particles: fireflies drifting over the panel, each
// wandering about its course and slowly cycling through the hues.
package scene

import (
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/modes/attract_particles/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Scene is the particles scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "particles",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

const (
	// baseSpeed is a firefly's top speed, in pixels a second; each flies at
	// half to all of it.
	baseSpeed = 30.0
	// radius is a firefly's size.
	radius = 3
)

// Hash keys of each firefly's fixed values.
const (
	keyX = iota + 1
	keyY
	keyDir
	keySpeed
	keyHue
	keyWander // and the next few
)

// draw paints the fireflies at c.T onto the glowing layer.
//
// Each firefly drifts along its own heading at its own speed, all hashed from
// its index. It does not fly straight: its heading wanders back and forth
// about that course, a sum of two slow sways at hashed rates, whose reach
// grows with Drift (none at 0, so it flies straight). Its sideways
// displacement is the integral of that sway, so its position stays a closed
// function of time. It wraps from one edge to the other, and its hue turns
// at a rate set by Glow.
func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.Density = min(p.Density, 0.2)
		p.Drift = min(p.Drift, 0.2)
		p.Glow = min(p.Glow, 0.35)
	}
	w, h := float64(c.W), float64(c.H)
	for i := range source.ParticleCount(c.W, c.H, p.Density) {
		k := uint32(i)
		dir := c.Rnd(k, keyDir) * 2 * math.Pi
		speed := (0.5 + c.Rnd(k, keySpeed)*0.5) * baseSpeed
		along := speed * c.T
		side := 0.0
		for j := range uint32(2) {
			// A sway of angular rate omega and heading reach a moves the
			// firefly sideways by speed*a/omega*sin(omega*t+phi).
			omega := 0.4 + c.Rnd(k, keyWander+j*2)*1.2
			phi := c.Rnd(k, keyWander+j*2+1) * 2 * math.Pi
			reach := p.Drift * math.Pi / 4
			side += speed * reach / omega * (math.Sin(omega*c.T+phi) - math.Sin(phi))
		}
		cos, sin := math.Cos(dir), math.Sin(dir)
		x := wrap(c.Rnd(k, keyX)*w+along*cos-side*sin, w)
		y := wrap(c.Rnd(k, keyY)*h+along*sin+side*cos, h)
		var col color.RGBA
		if c.Mono {
			col = kit.Gray(uint8(128 + p.Glow*127))
		} else {
			hue := c.Rnd(k, keyHue) + p.Glow*0.5*c.T
			col = source.HueToRGB(hue - math.Floor(hue))
		}
		kit.Disc(c.Fore, int(x), int(y), radius, col)
	}
}

// wrap places v on [0, n).
func wrap(v, n float64) float64 {
	v = math.Mod(v, n)
	if v < 0 {
		v += n
	}
	return v
}
