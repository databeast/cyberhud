// Package odometer renders a number on mechanical digit wheels: as the value
// changes, each digit rolls vertically to its next figure, and a higher wheel
// only turns while every wheel below it is rolling over from 9 to 0, exactly as
// a car odometer carries.
//
// Render is a pure function of its config and the value to show. It keeps no
// state and reads no clock: to animate a count, the caller interpolates the
// value itself (from + (to-from) * progress) and renders that each frame. A
// slow panel simply renders the final value. Rolling is a vertical offset of
// opaque glyph pixels, so it reads the same on 1-bit panels.
package odometer

import (
	"image"
	"image/color"
	"math"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// Config configures an odometer readout.
type Config struct {
	// Bounds is the pixel region the readout is placed in.
	Bounds image.Rectangle
	// Font is the bitmap face (nil means fonts.Default()).
	Font font.Face
	// Alignment positions the readout horizontally within Bounds.
	Alignment textlabel.Alignment
	// Foreground is the text color (zero value means opaque white).
	Foreground color.RGBA
	// Prefix and Suffix are static text around the number, e.g. "UP " and "s".
	Prefix, Suffix string
	// Decimals is the number of digits after the decimal point.
	Decimals int
	// Digits is the minimum number of integer digits. Set it to the width the
	// final value needs so the readout does not change width while counting.
	Digits int
	// BlankLeading draws leading zero wheels as blank instead of "0". A blank
	// wheel still rolls its "1" in when the count carries into it.
	BlankLeading bool
}

// wheel is one character position of the readout.
type wheel struct {
	static rune    // non-zero for a fixed character (prefix, point, suffix)
	digit  int     // figure currently showing
	roll   float64 // 0..1 progress toward the next figure
	blank  bool    // leading zero drawn blank
}

// Render draws value on the wheels. Negative values are drawn as zero: an
// odometer has no sign.
func Render(cfg Config, value float64) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	face := cfg.Font
	if face == nil {
		face = font.Default()
	}
	fg := cfg.Foreground
	if fg == (color.RGBA{}) {
		fg = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	}
	wheels := layoutWheels(cfg, math.Max(0, value))

	m := face.Metrics()
	textW := len(wheels) * m.GlyphAdvance
	if len(wheels) > 0 {
		textW = (len(wheels)-1)*m.GlyphAdvance + m.GlyphWidth
	}
	x := 0
	switch cfg.Alignment {
	case textlabel.Center:
		x = max(0, (w-textW)/2)
	case textlabel.Right:
		x = max(0, w-textW)
	}
	top := (h - m.GlyphHeight) / 2

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	// Glyphs are clipped to the text band so a rolling figure disappears at the
	// band's edge like a wheel behind a window.
	band := img.SubImage(image.Rect(0, max(0, top), w, min(h, top+m.GlyphHeight))).(*image.RGBA)
	for _, wh := range wheels {
		switch {
		case wh.static != 0:
			font.DrawGlyph(band, face, wh.static, x, top, fg)
		default:
			off := int(math.Round(wh.roll * float64(m.GlyphHeight)))
			if !wh.blank {
				font.DrawGlyph(band, face, rune('0'+wh.digit), x, top-off, fg)
			}
			if off > 0 {
				font.DrawGlyph(band, face, rune('0'+(wh.digit+1)%10), x, top-off+m.GlyphHeight, fg)
			}
		}
		x += m.GlyphAdvance
	}
	return &widgets.Sprite{Image: img, Position: cfg.Bounds.Min, Label: "odometer"}
}

// Text is the settled string Render would show for value with no wheel mid-roll,
// for measuring layout and for panels that draw it as a plain text row.
func Text(cfg Config, value float64) string {
	var out []rune
	for _, wh := range layoutWheels(cfg, math.Max(0, value)) {
		switch {
		case wh.static != 0:
			out = append(out, wh.static)
		case wh.blank:
			out = append(out, ' ')
		default:
			out = append(out, rune('0'+wh.digit))
		}
	}
	return string(out)
}

// layoutWheels resolves every character position for value.
//
// The lowest wheel turns continuously with the value. Each higher wheel stays
// put until the wheels below it read all nines, then rolls in step with the
// lowest wheel's final tenth of a turn: the carry.
func layoutWheels(cfg Config, v float64) []wheel {
	dec := max(0, cfg.Decimals)
	unit := math.Pow(10, -float64(dec)) // value of one step of the lowest wheel
	// Value counted in lowest-wheel steps, rounded off float noise so an exact
	// value such as 7.5 never reads as 7.4999 with its last wheel mid-roll.
	steps := math.Round(v/unit*1e6) / 1e6

	intDigits := max(1, cfg.Digits)
	for n := math.Floor(v); n >= math.Pow(10, float64(intDigits)); {
		intDigits++
	}
	places := intDigits + dec

	var wheels []wheel
	for _, r := range cfg.Prefix {
		wheels = append(wheels, wheel{static: r})
	}
	lowFrac := steps - math.Floor(steps)
	for i := 0; i < places; i++ {
		k := places - 1 - i // place index above the lowest wheel
		if i == intDigits {
			wheels = append(wheels, wheel{static: '.'})
		}
		scale := math.Pow(10, float64(k))
		digit := int(math.Mod(math.Floor(steps/scale), 10))
		roll := lowFrac
		if k > 0 {
			// Carry: only while every lower wheel reads 9.
			below := math.Mod(math.Floor(steps), scale)
			if below != scale-1 {
				roll = 0
			}
		}
		wh := wheel{digit: digit, roll: roll}
		if cfg.BlankLeading && i < intDigits-1 && digit == 0 && math.Floor(steps/(scale*10)) == 0 {
			wh.blank = true
		}
		wheels = append(wheels, wh)
	}
	for _, r := range cfg.Suffix {
		wheels = append(wheels, wheel{static: r})
	}
	return wheels
}
