package styles

import (
	"image/color"
	"math"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// stop is one color of a gradient, at a position from 0 (top) to 1 (bottom).
type stop struct {
	at float64
	c  color.RGBA
}

// palette is one color scheme: the gradient each line of text is shaded with
// from the top of its letters to the bottom, and the colors of everything
// around it.
type palette struct {
	text []stop
	// glow is the halo; its alpha is the halo's full strength.
	glow color.RGBA
	// ghostL and ghostR are the colour fringes left and right of the text.
	ghostL, ghostR color.RGBA
	cursor         color.RGBA
	// beam is a scanning beam's head; flash the white-hot line of a CRT collapse.
	beam, flash color.RGBA
	// accent is reported to the framework: the horizon is drawn in it.
	accent color.RGBA
}

func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xFF}
}

func rgba(v uint32, a uint8) color.RGBA {
	c := rgb(v)
	c.A = a
	return c
}

// palettes are the schemes source.AllowedPalettes names. None uses cyan; the
// single-phosphor tubes fringe in their own hue, as a real one would.
var palettes = map[string]palette{
	// Outrun chrome: pale gold to orange to hot pink, over a pink horizon.
	"sunset": {
		text:   []stop{{0, rgb(0xFFF6C8)}, {0.45, rgb(0xFFB547)}, {1, rgb(0xFF3F8E)}},
		glow:   rgba(0xFF2E88, 0xB0),
		ghostL: rgb(0xFF2A3A), ghostR: rgb(0x8C3CFF),
		cursor: rgb(0xFFD27A), beam: rgba(0xFFF0DC, 0xA0), flash: rgb(0xFFF6E8),
		accent: rgb(0xFF2D95),
	},
	// An amber terminal tube.
	"amber": {
		text:   []stop{{0, rgb(0xFFE7B0)}, {0.5, rgb(0xFFB000)}, {1, rgb(0xFF8A00)}},
		glow:   rgba(0xFF9A00, 0xB0),
		ghostL: rgb(0xB04A00), ghostR: rgb(0xFFD060),
		cursor: rgb(0xFFC040), beam: rgba(0xFFE0A0, 0xA0), flash: rgb(0xFFF0D0),
		accent: rgb(0xFFA000),
	},
	// A green P1 phosphor tube.
	"green": {
		text:   []stop{{0, rgb(0xD8FFD8)}, {0.5, rgb(0x4DFF7A)}, {1, rgb(0x18C048)}},
		glow:   rgba(0x20FF60, 0xA0),
		ghostL: rgb(0x0A7A2A), ghostR: rgb(0xB0FF90),
		cursor: rgb(0x80FF9A), beam: rgba(0xD0FFD0, 0xA0), flash: rgb(0xF0FFF0),
		accent: rgb(0x22E060),
	},
	// Polished chrome: white to steel, with the hard horizon line of a chrome
	// logo across the middle of the letters, over a steel-blue horizon.
	"chrome": {
		text: []stop{{0, rgb(0xFFFFFF)}, {0.46, rgb(0xC9D3E8)}, {0.5, rgb(0x4E5F80)},
			{0.56, rgb(0x8FA2C4)}, {1, rgb(0xEEF2FA)}},
		glow:   rgba(0x5A78C8, 0xA0),
		ghostL: rgb(0xFF3A50), ghostR: rgb(0x7A5CFF),
		cursor: rgb(0xE8EEF8), beam: rgba(0xFFFFFF, 0xA0), flash: rgb(0xFFFFFF),
		accent: rgb(0x6A84C8),
	},
}

var white = rgb(0xFFFFFF)

// paletteFor is the named palette for the panel. A 1-bit panel draws every
// color as on or off, so there everything is white: a gradient or tint would
// land either side of the on threshold at random.
func paletteFor(name string, ctx style.StyleContext) palette {
	p, ok := palettes[name]
	if !ok {
		p = palettes["sunset"]
	}
	if ctx.Cap().FadeStyle() == texteffect.Dissolve {
		return palette{
			text: []stop{{0, white}}, glow: white, ghostL: white, ghostR: white,
			cursor: white, beam: white, flash: white, accent: white,
		}
	}
	return p
}

// shadeAt is the gradient's color at t (0 top, 1 bottom).
func shadeAt(stops []stop, t float64) color.RGBA {
	if len(stops) == 0 {
		return white
	}
	if t <= stops[0].at {
		return stops[0].c
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].at {
			a, b := stops[i-1], stops[i]
			k := (t - a.at) / (b.at - a.at)
			mixc := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*k)) }
			return color.RGBA{mixc(a.c.R, b.c.R), mixc(a.c.G, b.c.G), mixc(a.c.B, b.c.B), 0xFF}
		}
	}
	return stops[len(stops)-1].c
}

// withStrength scales c's alpha by k (0..1).
func withStrength(c color.RGBA, k float64) color.RGBA {
	c.A = uint8(math.Round(float64(c.A) * math.Max(0, math.Min(1, k))))
	return c
}
