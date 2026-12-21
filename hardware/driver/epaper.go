package driver

// Ink is what a black/red/white e-paper pixel shows.
type Ink int

const (
	// InkPaper leaves the pixel white.
	InkPaper Ink = iota
	// InkBlack marks the pixel black.
	InkBlack
	// InkRed marks the pixel red.
	InkRed
)

// ClassifyTriColor maps a source pixel to the ink a tri-color e-paper panel
// should lay down. r, g and b are the 16-bit channels from image/color's RGBA().
//
// Modes draw bright content on a dark background and e-paper starts white, so
// bright content becomes ink and the dark background stays paper. Warm hues
// (red, orange, amber, yellow) become red ink at any brightness above
// MonoThreshold, so dim reds do not vanish and warning colors keep standing out
// from black content. Every other bright pixel becomes black ink.
func ClassifyTriColor(r, g, b uint32) Ink {
	if r > MonoThreshold && r >= g && b*2 < r {
		return InkRed
	}
	if Luminance(r, g, b) > MonoThreshold {
		return InkBlack
	}
	return InkPaper
}
