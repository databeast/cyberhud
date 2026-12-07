package postfx

import (
	"image"
	"image/color"
)

// Chroma returns the colour fringes of a misconverged CRT: two ghosts of src's
// shape, one tinted left and moved dx pixels left, the other tinted right and
// moved dx pixels right. Draw it beneath src, so the fringes show only along
// the edges. Picking both tints (rather than splitting src's own RGB channels)
// keeps the fringe colours in the caller's palette.
func Chroma(src *image.RGBA, dx int, left, right color.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	if dx == 0 {
		return out
	}
	a, w, h := alphaPlane(src)
	o := out.Rect.Min
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := a[y*w+x]
			if v == 0 {
				continue
			}
			plotMax(out, o.X+x-dx, o.Y+y, tinted(left, v))
			plotMax(out, o.X+x+dx, o.Y+y, tinted(right, v))
		}
	}
	return out
}
