package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/runtime/host"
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

// Disk temperature scale, in degrees Celsius: the thermometer bar runs from
// tempFloorC to tempCeilC, and the readout turns amber at tempWarnC, ramping
// to red at tempCeilC.
const (
	tempFloorC = 20
	tempWarnC  = 60
	tempCeilC  = 80
)

// tempColor is the color a disk's temperature is drawn in: plain below
// tempWarnC, then amber ramping to red. Like usageColor it carries meaning in
// hue only on color panels.
func tempColor(t host.Celsius, isColor bool) color.RGBA {
	if !isColor || t < tempWarnC {
		return usagePlain
	}
	return sharedcolor.Lerp(usageAmber, usageRed, min(1, float64(t-tempWarnC)/float64(tempCeilC-tempWarnC)))
}

// tempFill is where t falls on the thermometer, in [0,1].
func tempFill(t host.Celsius) float64 {
	return max(0, min(1, float64(t-tempFloorC)/float64(tempCeilC-tempFloorC)))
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
