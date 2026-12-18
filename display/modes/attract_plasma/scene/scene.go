// Package scene draws the plasma: a lava-lamp field of overlapping sine
// waves, colored through a cycling palette.
package scene

import (
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/modes/attract_plasma/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Scene is the plasma's scene, without its knobs; With binds them.
var Scene = kit.Scene{
	ID:      "plasma-frame",
	Palette: kit.Palette{BG: kit.Black, Hi: kit.White, Accent: kit.White, Glow: kit.RGBA(0xFFFFFF, 0x60)},
}

// With is the scene drawing at the knobs p.
func With(p source.Policy) kit.Scene {
	sc := Scene
	sc.Draw = func(c *kit.Canvas) { draw(c, p) }
	return sc
}

// draw paints the field at c.T onto the backdrop. The field is the sum of
// four sine waves (diagonal, circular from the centre, a modulated
// horizontal and a slanted one), mapped through a palette that cycles at
// CycleRate. BlobScale sets their spatial frequency. A grayscale or 1-bit
// panel gets the field as luminance.
func draw(c *kit.Canvas, p source.Policy) {
	w, h := c.W, c.H
	tiny := max(w, h) <= 16 && min(w, h) <= 8
	if tiny {
		p.BlobScale = min(p.BlobScale, 0.8)
		p.CycleRate = min(p.CycleRate, 0.9)
	}
	lum := c.Depth != panelcap.DepthColor
	t := c.T
	sf := p.BlobScale * 0.04
	paletteOffset := t * p.CycleRate
	for y := 0; y < h; y++ {
		fy := float64(y)
		for x := 0; x < w; x++ {
			fx := float64(x)
			v1 := math.Sin(fx*sf + t*0.7)
			cx := fx - float64(w)/2
			cy := fy - float64(h)/2
			v2 := math.Sin(math.Sqrt(cx*cx+cy*cy)*sf*1.5 - t*0.5)
			v3 := math.Sin(fy*sf*0.8 + math.Sin(fx*sf*0.5+t*0.3)*2.0)
			v4 := math.Sin((fx*sf*0.6+fy*sf*0.4)*1.2 + t*0.9)
			normalized := ((v1+v2+v3+v4)/4.0 + 1.0) / 2.0
			idx := math.Mod(normalized+paletteOffset, 1.0)
			if idx < 0 {
				idx += 1.0
			}
			kit.Plot(c.Back, x, y, cell(x, y, t, normalized, idx, tiny, lum))
		}
	}
}

// cell is one pixel's color. A panel of a few pixels shows only the field's
// crests, flickering on a checkerboard, so it reads as motion rather than mush.
func cell(x, y int, t, normalized, idx float64, tiny, lum bool) color.RGBA {
	if tiny {
		if normalized <= 0.72 || (x+y+int(t*8))%2 != 0 {
			return kit.Black
		}
		if lum {
			l := uint8(150 + idx*105)
			return color.RGBA{l, l, l, 255}
		}
		r, g, b := sharedcolor.HSVBytes(idx, 0.7, 0.85)
		return color.RGBA{r, g, b, 255}
	}
	if lum {
		l := uint8(idx * 255)
		return color.RGBA{l, l, l, 255}
	}
	r, g, b := sharedcolor.HSVBytes(idx, 0.85, 0.9)
	return color.RGBA{r, g, b, 255}
}
