package color

import "math"

// Conversions between the color models the attract modes work in. They take
// and return unit values (every channel 0..1), so a caller scales hue to its own
// unit and the result to its own channel range.

// HSV converts hue, saturation and value to red, green and blue. The hue wraps,
// so any value is a hue.
func HSV(h, s, v float64) (r, g, b float64) {
	h = math.Mod(h, 1.0)
	if h < 0 {
		h += 1.0
	}
	h *= 6.0
	i := int(h)
	f := h - float64(i)
	p := v * (1 - s)
	q := v * (1 - s*f)
	t := v * (1 - s*(1-f))
	switch i % 6 {
	case 0:
		return v, t, p
	case 1:
		return q, v, p
	case 2:
		return p, v, t
	case 3:
		return p, q, v
	case 4:
		return t, p, v
	default:
		return v, p, q
	}
}

// HSVBytes is HSV with each channel as a byte (truncated, as a 0..255 scale).
func HSVBytes(h, s, v float64) (r, g, b uint8) {
	fr, fg, fb := HSV(h, s, v)
	return Byte(fr), Byte(fg), Byte(fb)
}

// HSL converts hue, saturation and lightness to red, green and blue. The hue
// is a fraction of a turn.
func HSL(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l, l, l
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	return hslChannel(p, q, h+1.0/3.0), hslChannel(p, q, h), hslChannel(p, q, h-1.0/3.0)
}

func hslChannel(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	if t < 1.0/6.0 {
		return p + (q-p)*6.0*t
	}
	if t < 1.0/2.0 {
		return q
	}
	if t < 2.0/3.0 {
		return p + (q-p)*(2.0/3.0-t)*6.0
	}
	return p
}

// Byte is a unit value as a byte, truncated.
func Byte(f float64) uint8 { return uint8(f * 255) }
