package postfx

import (
	"image"
	"image/color"
)

// glowGain boosts the blurred coverage: a one-pixel stroke blurred over a wide
// window keeps only a small fraction of its alpha, too faint to read as light.
const glowGain = 3

// Glow returns the soft halo phosphor throws around everything drawn in src:
// src's coverage blurred over about radius pixels and tinted c, whose alpha is
// the halo's strength. Draw it beneath src. The result has src's bounds, so
// content nearer an edge than radius has its halo clipped there.
func Glow(src *image.RGBA, radius int, c color.RGBA) *image.RGBA {
	out := image.NewRGBA(src.Bounds())
	if radius < 1 || c.A == 0 {
		return out
	}
	a, w, h := alphaPlane(src)
	tmp := make([]int32, len(a))
	// Three box blurs approximate a gaussian of the requested reach.
	r := max(1, radius/2)
	for pass := 0; pass < 3; pass++ {
		boxH(a, tmp, w, h, r)
		boxV(tmp, a, w, h, r)
	}
	for y := 0; y < h; y++ {
		i := out.PixOffset(out.Rect.Min.X, out.Rect.Min.Y+y)
		for x := 0; x < w; x++ {
			if v := a[y*w+x] * glowGain; v > 0 {
				p := tinted(c, v)
				out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] = p.R, p.G, p.B, p.A
			}
			i += 4
		}
	}
	return out
}

// boxH is a horizontal box blur of radius r from src into dst, treating
// everything beyond the edges as empty.
func boxH(src, dst []int32, w, h, r int) {
	n := int32(2*r + 1)
	for y := 0; y < h; y++ {
		row := y * w
		var sum int32
		for x := 0; x <= r && x < w; x++ {
			sum += src[row+x]
		}
		for x := 0; x < w; x++ {
			dst[row+x] = sum / n
			if out := x - r; out >= 0 {
				sum -= src[row+out]
			}
			if in := x + r + 1; in < w {
				sum += src[row+in]
			}
		}
	}
}

// boxV is boxH down the columns.
func boxV(src, dst []int32, w, h, r int) {
	n := int32(2*r + 1)
	for x := 0; x < w; x++ {
		var sum int32
		for y := 0; y <= r && y < h; y++ {
			sum += src[y*w+x]
		}
		for y := 0; y < h; y++ {
			dst[y*w+x] = sum / n
			if out := y - r; out >= 0 {
				sum -= src[out*w+x]
			}
			if in := y + r + 1; in < h {
				sum += src[in*w+x]
			}
		}
	}
}
