package led

import (
	"image"
	"image/color"
)

// premultiply returns c (an opaque color) at alpha a in the alpha-premultiplied
// form image.RGBA stores: each channel scaled by a/255. Writing a full-strength
// channel with a lower alpha instead is out of range, and draw.Over wraps it
// when the sprite is composited, producing dark or garbled pixels.
func premultiply(c color.RGBA, a uint8) color.RGBA {
	scale := func(v uint8) uint8 { return uint8((uint32(v)*uint32(a) + 127) / 255) }
	return color.RGBA{R: scale(c.R), G: scale(c.G), B: scale(c.B), A: a}
}

// blendOver composites the premultiplied color src over the pixel at (x, y).
func blendOver(img *image.RGBA, x, y int, src color.RGBA) {
	dst := img.RGBAAt(x, y)
	inv := 255 - uint32(src.A)
	mix := func(s, d uint8) uint8 { return uint8(uint32(s) + (uint32(d)*inv+127)/255) }
	img.SetRGBA(x, y, color.RGBA{
		R: mix(src.R, dst.R),
		G: mix(src.G, dst.G),
		B: mix(src.B, dst.B),
		A: mix(src.A, dst.A),
	})
}
