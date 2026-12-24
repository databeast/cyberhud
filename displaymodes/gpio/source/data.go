package source

import (
	"image/color"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// GpioSnapshot is what a GPIO style places: the pin states, the list rows to
// draw and the colors the policy resolves to. A live function (a HIGH
// standalone pin, or an active bus) draws in Accent; a quiet one (a LOW pin)
// in Dimmed.
type GpioSnapshot struct {
	Pins []gpiomgr.PinState
	// Functions are the list rows to draw: every live function, or on a panel
	// too small for them all, the page the mode chose (see Pager).
	Functions []Function
	// Rows are a text view's rows to draw (the bus view's, see BusRows; the
	// panel view's, see PanelRows): the page the mode chose, empty unless the
	// style draws one of them.
	Rows []TextRow
	// Page and Pages are the shown page's index and the page count; Pages is
	// 1 when the list is not paged.
	Page, Pages int
	Accent      color.RGBA
	Dimmed      color.RGBA
	// Color reports whether the policy colors the view; without it, text and
	// pads draw bright in Accent.
	Color bool
}

// SnapshotOf is the view of pins under policy p, unpaged: every live function.
func SnapshotOf(pins []gpiomgr.PinState, p Policy) GpioSnapshot {
	accent := p.FGColor.RGBA()
	return GpioSnapshot{
		Pins:      pins,
		Functions: LiveFunctions(pins),
		Pages:     1,
		Accent:    accent,
		Dimmed:    sharedcolor.Dim(accent),
		Color:     p.Color,
	}
}
