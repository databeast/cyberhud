// Package scene draws shapes: regular polygons scattered over the panel, each
// turning steadily and pulsing in size.
package scene

import (
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/databeast/cyberhud/display/modes/attract_shapes/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/raster"
)

// Scene is the shapes scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "shapes-frame",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

// Hash keys of each shape's fixed values.
const (
	keyX = iota + 1
	keyY
	keySize
	keyAngle
	keyHue
)

// draw paints the shapes at c.T. Shape i sits at a fixed place with a fixed
// size and hue, all drawn from the seed by its index, so raising the count
// adds shapes without moving the others. Every shape turns a quarter turn
// per second and pulses between half and one and a half times its size,
// PulseRate times a second, each a little behind the one before. A colour
// panel fills them translucent; a 1-bit panel draws their outlines.
func draw(c *kit.Canvas, p source.Policy) {
	if max(c.W, c.H) <= 16 && min(c.W, c.H) <= 8 {
		p.ShapeCount = min(p.ShapeCount, 2)
		p.Complexity = min(p.Complexity, 4)
		p.PulseRate = min(p.PulseRate, 0.8)
	}
	baseRadius := float64(min(c.W, c.H)) * 0.08
	for i := range p.ShapeCount {
		k := uint32(i)
		cx := c.Rnd(k, keyX) * float64(c.W)
		cy := c.Rnd(k, keyY) * float64(c.H)
		size := baseRadius * (0.5 + c.Rnd(k, keySize))
		angle := c.Rnd(k, keyAngle)*2*math.Pi + c.T*math.Pi/2
		scale := 1.0 + 0.5*math.Sin(c.T*p.PulseRate*2*math.Pi+float64(i)*0.7)
		verts := vertices(cx, cy, size*scale, p.Complexity, angle)
		if c.Mono {
			outline(c.Fore, verts, c.Pal.Hi)
			continue
		}
		fill := hue(c.Rnd(k, keyHue) * 360)
		fillPolygon(c.Fore, verts, c.Tint(fill, 200.0/255))
		outline(c.Fore, verts, lighter(fill))
	}
}

type vertex struct{ X, Y float64 }

// vertices are the corners of a regular polygon.
func vertices(cx, cy, radius float64, sides int, angle float64) []vertex {
	v := make([]vertex, sides)
	for i := range v {
		theta := angle + float64(i)*2*math.Pi/float64(sides)
		v[i] = vertex{cx + radius*math.Cos(theta), cy + radius*math.Sin(theta)}
	}
	return v
}

// outline draws the polygon's edges.
func outline(img *image.RGBA, v []vertex, col color.RGBA) {
	for i := range v {
		a, b := v[i], v[(i+1)%len(v)]
		raster.Walk(int(math.Round(a.X)), int(math.Round(a.Y)), int(math.Round(b.X)), int(math.Round(b.Y)),
			func(x, y int) bool {
				kit.Plot(img, x, y, col)
				return true
			})
	}
}

// fillPolygon fills the polygon a scanline at a time.
func fillPolygon(img *image.RGBA, v []vertex, col color.RGBA) {
	minY, maxY := v[0].Y, v[0].Y
	for _, p := range v {
		minY, maxY = math.Min(minY, p.Y), math.Max(maxY, p.Y)
	}
	b := img.Bounds()
	for y := max(int(math.Floor(minY)), b.Min.Y); y <= min(int(math.Ceil(maxY)), b.Max.Y-1); y++ {
		fy := float64(y) + 0.5
		var xs []float64
		for i := range v {
			a, c := v[i], v[(i+1)%len(v)]
			if (a.Y <= fy && c.Y > fy) || (c.Y <= fy && a.Y > fy) {
				xs = append(xs, a.X+(fy-a.Y)/(c.Y-a.Y)*(c.X-a.X))
			}
		}
		sort.Float64s(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			for x := max(int(math.Ceil(xs[i])), b.Min.X); x <= min(int(math.Floor(xs[i+1])), b.Max.X-1); x++ {
				kit.Plot(img, x, y, col)
			}
		}
	}
}

// hue is the fully saturated colour at h degrees.
func hue(h float64) color.RGBA {
	h = math.Mod(h, 360)
	x := 1 - math.Abs(math.Mod(h/60, 2)-1)
	var r, g, b float64
	switch {
	case h < 60:
		r, g = 1, x
	case h < 120:
		r, g = x, 1
	case h < 180:
		g, b = 1, x
	case h < 240:
		g, b = x, 1
	case h < 300:
		r, b = x, 1
	default:
		r, b = 1, x
	}
	return color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255}
}

// lighter is col brightened a little, for an outline that defines the fill.
func lighter(col color.RGBA) color.RGBA {
	up := func(v uint8) uint8 { return uint8(min(int(v)+40, 255)) }
	return color.RGBA{up(col.R), up(col.G), up(col.B), 255}
}
