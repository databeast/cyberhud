package borderframe

import (
	"image"
	"math"
)

// premultiply converts img in place from straight alpha, which the
// pipeline's per-pixel steps (tint, reveal, flash, scan line, glow) work in,
// to the premultiplied alpha that image.RGBA compositing and the sprite
// contract require: each color channel scaled by alpha, so none exceeds it.
func premultiply(img *image.RGBA) {
	for i := 0; i+3 < len(img.Pix); i += 4 {
		a := uint32(img.Pix[i+3])
		if a == 255 {
			continue
		}
		img.Pix[i+0] = uint8((uint32(img.Pix[i+0])*a + 127) / 255)
		img.Pix[i+1] = uint8((uint32(img.Pix[i+1])*a + 127) / 255)
		img.Pix[i+2] = uint8((uint32(img.Pix[i+2])*a + 127) / 255)
	}
}

// applyOpacity scales every pixel of the premultiplied img by the effective
// opacity factor: color and alpha alike, so the pixels stay premultiplied.
// Opacity semantics:
//   - nil: unset, full opacity, no modification (early return).
//   - *0.0: fully transparent, every pixel cleared.
//   - *1.0: full opacity, no modification (early return).
//   - *v where 0 < v < 1: each channel = round(channel * v).
//   - Values outside [0.0, 1.0] are clamped.
func applyOpacity(img *image.RGBA, opacity *float64) {
	if opacity == nil {
		return
	}

	// Clamp to [0.0, 1.0].
	v := *opacity
	if v < 0.0 {
		v = 0.0
	} else if v > 1.0 {
		v = 1.0
	}

	// Full opacity: no modification needed.
	if v == 1.0 {
		return
	}

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		rowStart := (y - bounds.Min.Y) * img.Stride
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := rowStart + (x-bounds.Min.X)*4
			if img.Pix[i+3] == 0 {
				continue
			}
			for c := 0; c < 4; c++ {
				img.Pix[i+c] = uint8(math.Round(float64(img.Pix[i+c]) * v))
			}
		}
	}
}
