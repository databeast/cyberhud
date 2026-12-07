package postfx

import (
	"image"
	"math"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Tear returns src with horizontal bands knocked sideways, the sync tearing of
// a signal breaking up. amount runs from 0 (src unchanged) to 1 (the most
// bands torn, each moved up to maxShift pixels). seed picks the band layout and
// each band's shift; changing it between frames makes the tear jump. Pixels
// pushed past an edge are lost, and the gap a band leaves stays empty.
func Tear(src *image.RGBA, amount float64, seed uint32, maxShift int) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(b)
	amount = math.Max(0, math.Min(1, amount))
	w, h := b.Dx(), b.Dy()
	tallest := uint32(max(2, h/8))
	band := uint32(0)
	for y := 0; y < h; band++ {
		bh := 1 + int(texteffect.Hash(seed, band, 1)%tallest)
		shift := 0
		// More bands tear as the amount rises; untorn bands copy straight.
		if amount > 0 && maxShift > 0 && float64(texteffect.Hash(seed, band, 2)%1000) < 1000*0.8*amount {
			s := int(texteffect.Hash(seed, band, 3)%uint32(2*maxShift+1)) - maxShift
			shift = int(math.Round(float64(s) * amount))
		}
		for row := y; row < min(h, y+bh); row++ {
			srcRow := src.PixOffset(b.Min.X, b.Min.Y+row)
			dstRow := out.PixOffset(b.Min.X, b.Min.Y+row)
			// Copy the part of the row that stays on the layer after the shift.
			x0 := max(0, shift)
			x1 := min(w, w+shift)
			if x1 > x0 {
				copy(out.Pix[dstRow+4*x0:dstRow+4*x1], src.Pix[srcRow+4*(x0-shift):srcRow+4*(x1-shift)])
			}
		}
		y += bh
	}
	return out
}
