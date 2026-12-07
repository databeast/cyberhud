// Package postfx holds pixel post-processing effects for a rendered layer: the
// phosphor glow, dark outline, colour fringing, sync tearing, power-off
// collapse and scanlines of an old CRT.
//
// Each effect is a pure function. A layer effect takes a premultiplied
// *image.RGBA (typically text a style rasterized into a panel-sized layer) and
// returns a new image, never modifying its input: Glow, Outline and Chroma
// return a companion layer meant to be drawn beneath the source, Tear and
// Collapse return a transformed copy of it. Scanlines is an overlay sprite
// drawn over everything. Animated effects take a texteffect.Progress, a seed,
// or a frame instant, never a clock, so the same inputs always give the same
// pixels and snapshots are deterministic.
//
// Mono (1-bit) panels: Outline, Tear and Collapse keep every pixel fully on or
// off when their input does, and are safe there. Glow, Chroma and Scanlines
// work in partial alpha and tint, which a 1-bit panel cannot show; styles
// should skip them on panels whose fade style is texteffect.Dissolve.
package postfx

import (
	"image"
	"image/color"
)

// alphaPlane copies src's alpha channel into a flat w*h slice.
func alphaPlane(src *image.RGBA) (a []int32, w, h int) {
	b := src.Bounds()
	w, h = b.Dx(), b.Dy()
	a = make([]int32, w*h)
	for y := 0; y < h; y++ {
		i := src.PixOffset(b.Min.X, b.Min.Y+y)
		for x := 0; x < w; x++ {
			a[y*w+x] = int32(src.Pix[i+3])
			i += 4
		}
	}
	return a, w, h
}

// tinted is c at coverage a (0..255) as a premultiplied pixel, c's own alpha
// scaling the coverage.
func tinted(c color.RGBA, a int32) color.RGBA {
	if a > 255 {
		a = 255
	}
	if a <= 0 {
		return color.RGBA{}
	}
	al := uint32(a) * uint32(c.A) / 255
	return color.RGBA{
		uint8(uint32(c.R) * al / 255),
		uint8(uint32(c.G) * al / 255),
		uint8(uint32(c.B) * al / 255),
		uint8(al),
	}
}

// plotMax writes c into img at (x, y) keeping, per channel, the larger of the
// pixel already there and c. Both are premultiplied, so the result is too.
// Points outside img are ignored.
func plotMax(img *image.RGBA, x, y int, c color.RGBA) {
	if !(image.Point{x, y}.In(img.Rect)) {
		return
	}
	i := img.PixOffset(x, y)
	p := img.Pix[i : i+4 : i+4]
	p[0] = max(p[0], c.R)
	p[1] = max(p[1], c.G)
	p[2] = max(p[2], c.B)
	p[3] = max(p[3], c.A)
}
