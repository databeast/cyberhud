package postfx

import (
	"image"
	"image/color"
)

// Outline returns src's shape grown by radius pixels in every direction and
// filled with c: drawn beneath src in a dark color it is a keyline that holds
// text clear of a busy background. Coverage is carried over unchanged, so a
// binary (1-bit) source gives a binary outline.
func Outline(src *image.RGBA, radius int, c color.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	if radius < 1 {
		return out
	}
	a, w, h := alphaPlane(src)
	tmp := make([]int32, len(a))
	// A square dilation is separable: the row maximum, then the column maximum.
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var m int32
			for k := max(0, x-radius); k <= min(w-1, x+radius); k++ {
				m = max(m, a[y*w+k])
			}
			tmp[y*w+x] = m
		}
	}
	for y := 0; y < h; y++ {
		i := out.PixOffset(out.Rect.Min.X, out.Rect.Min.Y+y)
		for x := 0; x < w; x++ {
			var m int32
			for k := max(0, y-radius); k <= min(h-1, y+radius); k++ {
				m = max(m, tmp[k*w+x])
			}
			if m > 0 {
				p := tinted(c, m)
				out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = p.R, p.G, p.B, p.A
			}
			i += 4
		}
	}
	return out
}
