// Package scene draws the starfield: stars streaming out of a vanishing point
// at the centre, speeding up and brightening as they near the edges, each
// trailing a short streak back toward the centre.
package scene

import (
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/modes/attract_starfield/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// Scene is the starfield scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "starfield",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

const (
	// pxPerSec is a star's base outward speed, before its layer and the
	// perspective acceleration.
	pxPerSec = 60.0
	// accel is the perspective term: a star r pixels out moves 1+accel*r
	// times faster than at the centre.
	accel = 0.02
	// maxTrail is the longest streak, in pixels.
	maxTrail = 20
)

// Hash keys of each star slot's values.
const (
	keyLayer = iota + 1
	keyPhase
	keyAngle
)

// draw paints the stars at c.T onto the glowing layer.
//
// Every star slot flies the same life over and over: born at the centre, it
// travels out along a heading, accelerating with distance, so its distance
// after t seconds is r(t) = (e^(accel*k*t) - 1)/accel for its speed k. A life
// lasts until the star would reach the panel's far corner; a star that leaves
// by a nearer edge spends the rest of it out of sight. Each life of a slot
// takes a fresh heading, and the slots start at scattered points of their
// lives, so the field is full from the first frame.
func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.Density = min(p.Density, 0.2)
		p.Layers = min(p.Layers, 2)
	}
	cx, cy := float64(c.W)/2, float64(c.H)/2
	corner := math.Hypot(cx, cy)
	count := min(max(int(float64(c.W*c.H)*p.Density/512.0), 4), 500)
	layers := max(p.Layers, 1)
	for i := range count {
		k := uint32(i)
		layer := c.Pick(layers, k, keyLayer)
		depth := float64(layer+1) / float64(layers)
		speed := (0.5 + depth*1.5) * pxPerSec
		life := math.Log1p(accel*corner) / (accel * speed)
		at := c.T + c.Rnd(k, keyPhase)*life
		n := math.Floor(at / life)
		age := at - n*life
		angle := c.Rnd(k, keyAngle+uint32(int32(n))*4) * 2 * math.Pi
		dist := math.Expm1(accel*speed*age) / accel
		star(c, cx, cy, angle, dist, corner, depth)
	}
}

// star draws one star dist pixels out along angle, with a streak back toward
// the centre that lengthens with distance and depth. Stars farther out are
// brighter.
func star(c *kit.Canvas, cx, cy, angle, dist, corner, depth float64) {
	cos, sin := math.Cos(angle), math.Sin(angle)
	x, y := cx+cos*dist, cy+sin*dist
	if x < 0 || y < 0 || x >= float64(c.W) || y >= float64(c.H) {
		return
	}
	bright := 55 + 200*dist/corner
	kit.Plot(c.Fore, int(x), int(y), gray(bright))
	trail := min(int(dist*0.15*depth), maxTrail)
	for t := 1; t <= trail; t++ {
		frac := float64(t) / float64(trail)
		kit.Plot(c.Fore, int(x-cos*float64(t)), int(y-sin*float64(t)), gray(bright*(1-frac*0.8)))
	}
}

func gray(v float64) color.RGBA {
	l := uint8(math.Max(0, math.Min(255, v)))
	return color.RGBA{l, l, l, 255}
}
