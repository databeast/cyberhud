// Package scene draws bokeh: soft out-of-focus light circles drifting across
// the panel, overlapping and blending.
package scene

import (
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/modes/attract_bokeh/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Scene is the bokeh scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "bokeh-circles",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x50)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

// Hash keys of each circle's fixed values.
const (
	keyX = iota + 1
	keyY
	keyRadius
	keyAngle
	keySpeed
	keyHue
	keyOpacity
	keyJitter
)

// draw paints the circles at c.T. Circle i has a fixed start, heading, speed
// (20-60 px/s), size, hue and peak opacity, all hashed from its index, and
// drifts in a straight line. It leaves one edge and comes back in at the
// opposite one; each time it wraps along its main direction of travel, the
// other coordinate shifts by an amount hashed from the wrap count, while it
// is off the panel, so no circle repeats a track. Each is a radial gradient,
// full at the centre and clear at the rim.
func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.Density = min(p.Density, 0.2)
		p.SizeVariance = min(p.SizeVariance, 0.35)
		p.Saturation = min(p.Saturation, 0.6)
	}
	w, h := float64(c.W), float64(c.H)
	short := math.Min(w, h)
	minR, maxR := 0.02*short, 0.15*short
	mid, spread := (minR+maxR)/2, (maxR-minR)/2
	for i := range source.CircleCount(c.W, c.H, p.Density) {
		k := uint32(i)
		r := math.Max(1, math.Min(maxR, math.Max(minR, mid+(c.Rnd(k, keyRadius)*2-1)*spread*p.SizeVariance)))
		angle := c.Rnd(k, keyAngle) * 2 * math.Pi
		speed := 20 + c.Rnd(k, keySpeed)*40
		dx, dy := math.Cos(angle)*speed, math.Sin(angle)*speed
		x0, y0 := c.Rnd(k, keyX)*w, c.Rnd(k, keyY)*h
		var x, y float64
		if math.Abs(dx) >= math.Abs(dy) {
			var wraps float64
			x, wraps = wrap(x0+dx*c.T, w, r)
			y, _ = wrap(y0+dy*c.T+jitter(c, k, wraps)*h, h, r)
		} else {
			var wraps float64
			y, wraps = wrap(y0+dy*c.T, h, r)
			x, _ = wrap(x0+dx*c.T+jitter(c, k, wraps)*w, w, r)
		}
		opacity := 0.15 + c.Rnd(k, keyOpacity)*0.45
		blob(c, x, y, r, opacity, lightColor(c, p, c.Rnd(k, keyHue)*360))
	}
}

// wrap places v on a line of length n that a circle of radius r leaves at
// either end and re-enters at the other, and counts the wraps.
func wrap(v, n, r float64) (float64, float64) {
	span := n + 2*r
	wraps := math.Floor((v + r) / span)
	return v - wraps*span, wraps
}

// jitter is circle k's offset after its nth wrap: none before the first.
func jitter(c *kit.Canvas, k uint32, n float64) float64 {
	if n == 0 {
		return 0
	}
	return c.Rnd(k, keyJitter+uint32(int32(n))*8)
}

// lightColor is a circle's colour: its hue at the policy's saturation, or
// white on a 1-bit panel, where the gradient becomes luminance.
func lightColor(c *kit.Canvas, p source.Policy, hue float64) color.RGBA {
	if c.Mono {
		return kit.White
	}
	r, g, b := sharedcolor.HSL(hue/360, p.Saturation, 0.6)
	return color.RGBA{sharedcolor.Byte(r), sharedcolor.Byte(g), sharedcolor.Byte(b), 255}
}

// blob paints one soft circle onto the glowing layer: col at opacity at the
// centre, fading linearly to nothing at the rim, blended over what is there
// (dithered on a 1-bit panel).
func blob(c *kit.Canvas, cx, cy, r, opacity float64, col color.RGBA) {
	b := c.Fore.Bounds()
	for py := max(int(math.Floor(cy-r)), b.Min.Y); py < min(int(math.Ceil(cy+r)), b.Max.Y); py++ {
		for px := max(int(math.Floor(cx-r)), b.Min.X); px < min(int(math.Ceil(cx+r)), b.Max.X); px++ {
			ddx, ddy := float64(px)+0.5-cx, float64(py)+0.5-cy
			dist := math.Sqrt(ddx*ddx + ddy*ddy)
			if dist >= r {
				continue
			}
			a := (1 - dist/r) * opacity
			if c.Mono {
				// A 1-bit panel has no translucency: the gradient is an
				// ordered dither, each pixel fully lit or left alone.
				if texteffect.Coverage(px, py, texteffect.Fade(1-a), texteffect.Dissolve) != 0 {
					kit.Plot(c.Fore, px, py, col)
				}
				continue
			}
			kit.Plot(c.Fore, px, py, color.RGBA{col.R, col.G, col.B, uint8(math.Round(a * 255))})
		}
	}
}
