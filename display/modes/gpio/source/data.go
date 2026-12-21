package source

import (
	"image/color"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// GpioSnapshot is what a GPIO style places: the pin states and the colors the
// policy resolves to. A live function (a HIGH standalone pin, or an active
// bus) draws in Accent; a quiet one (a LOW pin) in Dimmed.
type GpioSnapshot struct {
	Pins   []gpiomgr.PinState
	Accent color.RGBA
	Dimmed color.RGBA
	// Color reports whether the policy colors the view; without it, text and
	// pads draw bright in Accent.
	Color bool
}

// SnapshotOf is the view of pins under policy p.
func SnapshotOf(pins []gpiomgr.PinState, p Policy) GpioSnapshot {
	accent := p.FGColor.RGBA()
	return GpioSnapshot{Pins: pins, Accent: accent, Dimmed: sharedcolor.Dim(accent), Color: p.Color}
}
