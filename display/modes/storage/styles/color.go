package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

var (
	usagePlain = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	usageAmber = color.RGBA{R: 230, G: 170, B: 0, A: 255}
	usageRed   = color.RGBA{R: 230, G: 40, B: 30, A: 255}
)

// usageColor is the color a mount's row and bar are drawn in, from the
// pressure the mode judged: plain without pressure, amber ramping to red as
// it rises.
//
// isColor gates the encoding: grayscale and mono panels cannot carry meaning
// in hue, so they always get the plain foreground and the bar's fill level
// carries the magnitude.
func usageColor(p source.Pressure, isColor bool) color.RGBA {
	if !isColor || !p.Warn {
		return usagePlain
	}
	return sharedcolor.Lerp(usageAmber, usageRed, p.Level)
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
