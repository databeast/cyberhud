package wayland

import (
	"image"
	"image/color"
)

// shmFormat is a wl_shm pixel format code. Wayland names formats by the
// order of the channels in a little-endian 32-bit word, so the byte order in
// memory is the reverse of the name.
type shmFormat uint32

const (
	// formatXRGB8888 is B, G, R, unused in memory. Every compositor supports it.
	formatXRGB8888 shmFormat = 1
	// formatXBGR8888 is R, G, B, unused in memory: the layout of image.RGBA, so
	// frames copy straight across. Support is optional.
	formatXBGR8888 shmFormat = 0x34324258
)

func (f shmFormat) String() string {
	switch f {
	case formatXRGB8888:
		return "XRGB8888"
	case formatXBGR8888:
		return "XBGR8888"
	default:
		return "unknown"
	}
}

// chooseFormat picks the buffer format: XBGR8888 when the compositor offers
// it, otherwise the mandatory XRGB8888.
func chooseFormat(offered []shmFormat) shmFormat {
	for _, f := range offered {
		if f == formatXBGR8888 {
			return formatXBGR8888
		}
	}
	return formatXRGB8888
}

// copyFrame writes src into a w x h buffer of the given stride and format.
// Pixels of src outside its bounds, or beyond w x h, are not written; the
// buffer keeps whatever it held there. The alpha channel is dropped: the
// surface is opaque.
func copyFrame(dst []byte, stride, w, h int, format shmFormat, src image.Image) {
	b := src.Bounds()
	cw := min(w, b.Dx())
	ch := min(h, b.Dy())
	if cw <= 0 || ch <= 0 {
		return
	}

	if rgba, ok := src.(*image.RGBA); ok {
		for y := 0; y < ch; y++ {
			srow := rgba.Pix[rgba.PixOffset(b.Min.X, b.Min.Y+y):][:cw*4]
			drow := dst[y*stride:][:cw*4]
			if format == formatXBGR8888 {
				copy(drow, srow)
				continue
			}
			for x := 0; x < cw*4; x += 4 {
				drow[x+0] = srow[x+2]
				drow[x+1] = srow[x+1]
				drow[x+2] = srow[x+0]
				drow[x+3] = 0xff
			}
		}
		return
	}

	for y := 0; y < ch; y++ {
		drow := dst[y*stride:][:cw*4]
		for x := 0; x < cw; x++ {
			c := color.RGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.RGBA)
			p := drow[x*4:][:4]
			if format == formatXBGR8888 {
				p[0], p[1], p[2] = c.R, c.G, c.B
			} else {
				p[0], p[1], p[2] = c.B, c.G, c.R
			}
			p[3] = 0xff
		}
	}
}
