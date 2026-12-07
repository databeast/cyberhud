package postfx

import (
	"image"
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Phases of a CRT power-off, as fractions of the whole effect: the picture
// squashes to a line by collapseSquash, the line shrinks to a dot by
// collapseShrink, and the dot dies by the end.
const (
	collapseSquash = 0.5
	collapseShrink = 0.85
	// collapseStretch is how much wider the picture spreads as it squashes.
	collapseStretch = 0.08
	// collapseHeat is how far the squashing picture whitens toward the flash.
	collapseHeat = 0.8
)

// Collapse returns src as an old CRT switching off at progress p: the picture
// squashes vertically into a bright line through the middle of the layer,
// whitening toward flash as it goes, the line shrinks to a dot, and the dot
// fades. p 0 returns src itself; p 1 an empty layer. Run p from 1 down to 0 and
// it is the tube warming up instead.
//
// Every pixel stays fully on or off when src's are and flash is opaque, so it
// reads on a 1-bit panel.
func Collapse(src *image.RGBA, p texteffect.Progress, flash color.RGBA) *image.RGBA {
	p = p.Clamp()
	if p <= 0 {
		return src
	}
	b := src.Bounds()
	out := image.NewRGBA(b)
	if p >= 1 {
		return out
	}
	x0, x1, ok := inkSpan(src)
	if !ok {
		return out
	}
	w, h := b.Dx(), b.Dy()
	cx, cy := float64(w)/2, float64(h)/2
	flash.A = 0xFF

	switch {
	case p < collapseSquash:
		q := float64(texteffect.Progress(float64(p) / collapseSquash).Ease())
		sy := 1 - q*(1-1/float64(h))
		sx := 1 + collapseStretch*q
		heat := q * collapseHeat
		for y := 0; y < h; y++ {
			ty := int(math.Floor(cy + (float64(y)+0.5-cy)*sy))
			i := src.PixOffset(b.Min.X, b.Min.Y+y)
			for x := 0; x < w; x++ {
				px := src.Pix[i : i+4 : i+4]
				i += 4
				if px[3] == 0 {
					continue
				}
				tx := int(math.Floor(cx + (float64(x)+0.5-cx)*sx))
				plotMax(out, b.Min.X+tx, b.Min.Y+ty, heated(px, flash, heat))
			}
		}
	case p < collapseShrink:
		q := float64(texteffect.Progress((float64(p) - collapseSquash) / (collapseShrink - collapseSquash)).Ease())
		lo := cx + (float64(x0)-cx)*(1+collapseStretch)
		hi := cx + (float64(x1)-cx)*(1+collapseStretch)
		lo += (cx - 1 - lo) * q
		hi += (cx + 1 - hi) * q
		y := b.Min.Y + int(cy)
		for x := int(math.Floor(lo)); x <= int(math.Ceil(hi)); x++ {
			plotMax(out, b.Min.X+x, y, flash)
		}
	default:
		q := (float64(p) - collapseShrink) / (1 - collapseShrink)
		// The dot holds, then winks out: a fade would dither away on 1-bit.
		if q < 0.6 {
			x, y := b.Min.X+int(cx), b.Min.Y+int(cy)
			for _, d := range [][2]int{{0, 0}, {-1, 0}, {0, -1}, {-1, -1}} {
				plotMax(out, x+d[0], y+d[1], flash)
			}
		}
	}
	return out
}

// heated mixes a premultiplied pixel toward flash by k, keeping its coverage.
func heated(px []uint8, flash color.RGBA, k float64) color.RGBA {
	a := float64(px[3])
	mixc := func(v, f uint8) uint8 {
		target := float64(f) * a / 255
		return uint8(math.Round(float64(v) + (target-float64(v))*k))
	}
	return color.RGBA{mixc(px[0], flash.R), mixc(px[1], flash.G), mixc(px[2], flash.B), px[3]}
}

// inkSpan is the horizontal extent of everything drawn in src, in src-relative
// columns [x0, x1]. ok is false for an empty layer.
func inkSpan(src *image.RGBA) (x0, x1 int, ok bool) {
	b := src.Bounds()
	x0, x1 = b.Dx(), -1
	for y := 0; y < b.Dy(); y++ {
		i := src.PixOffset(b.Min.X, b.Min.Y+y)
		for x := 0; x < b.Dx(); x++ {
			if src.Pix[i+3] != 0 {
				x0 = min(x0, x)
				x1 = max(x1, x)
			}
			i += 4
		}
	}
	return x0, x1, x1 >= x0
}
