package driver

// MonoThreshold is the BT.601 luminance threshold used by 1-bit panels to
// decide whether a pixel is "on": 0x3000, about 19% of full scale (0xFFFF), not
// the midpoint. Luminance returns values on the same 0..0xFFFF scale, so the
// comparison is Luminance(...) vs MonoThreshold.
const MonoThreshold uint32 = 0x3000

// Luminance returns the BT.601 perceptual luminance of an RGB triple using the
// integer coefficients (299, 587, 114)/1000. Inputs are the 32-bit channel
// values as returned by image/color's RGBA(). Callers compare the result
// against MonoThreshold to drive 1-bit (black/white) panels. All e-paper
// drivers (ssd1680, ssd1681, ssd1681_tricolor, uc8179, epd4in26) share one
// polarity: modes draw bright content on a dark background and e-paper starts
// white, so a bright source pixel becomes ink and the dark background stays
// paper.
func Luminance(r, g, b uint32) uint32 {
	return (299*r + 587*g + 114*b) / 1000
}
