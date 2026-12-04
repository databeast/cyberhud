package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/style"
)

// Usage thresholds, as fractions of capacity. Below usageWarn a filesystem
// is healthy and carries no color; from usageWarn it turns amber, ramping to
// red at usageCritical. 85% is the common production warning level.
const (
	usageWarn     = 0.85
	usageCritical = 0.95
)

var (
	usagePlain = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	usageAmber = color.RGBA{R: 230, G: 170, B: 0, A: 255}
	usageRed   = color.RGBA{R: 230, G: 40, B: 30, A: 255}
)

// usageColor maps a fill fraction in [0,1] to the color its row and bar are
// drawn in. Color marks only a filesystem that needs attention: plain below
// usageWarn, amber from usageWarn ramping to red at usageCritical, red above.
//
// isColor gates the encoding: grayscale and mono panels cannot carry meaning
// in hue, so they always get the plain foreground and the bar's fill level
// carries the magnitude.
func usageColor(fill float64, isColor bool) color.RGBA {
	if !isColor || fill < usageWarn {
		return usagePlain
	}
	if fill >= usageCritical {
		return usageRed
	}
	return lerpRGBA(usageAmber, usageRed, (fill-usageWarn)/(usageCritical-usageWarn))
}

// lerpRGBA linearly interpolates between two colors at t in [0,1].
func lerpRGBA(a, b color.RGBA, t float64) color.RGBA {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return color.RGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*t),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*t),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*t),
		A: 255,
	}
}

// isColorPanel reports whether the panel can render color, from the style
// context capability. Grayscale and mono fall back to level/ordering encoding.
func isColorPanel(ctx style.StyleContext) bool {
	return ctx.Cap() >= style.ColorSlow
}

// barBackground returns the progress-bar track color for the panel type: a dark
// gray track on color panels, transparent on mono/grayscale where a filled track
// would smear the 1-bit output.
func barBackground(isColor bool) color.RGBA {
	if isColor {
		return color.RGBA{R: 40, G: 40, B: 40, A: 255}
	}
	return color.RGBA{R: 0, G: 0, B: 0, A: 0}
}
