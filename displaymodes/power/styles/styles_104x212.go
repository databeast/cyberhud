package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 104x212 panels.

var (
	MonoSlow104x212Style      = def{id: style.ID{Cap: style.MonoSlow, W: 104, H: 212}}
	MonoFast104x212Style      = def{id: style.ID{Cap: style.MonoFast, W: 104, H: 212}}
	GrayscaleSlow104x212Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212}}
	GrayscaleFast104x212Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212}}
	ColorSlow104x212Style     = def{id: style.ID{Cap: style.ColorSlow, W: 104, H: 212}}
	ColorFast104x212Style     = def{id: style.ID{Cap: style.ColorFast, W: 104, H: 212}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow104x212BatteryStyle      = subOf(MonoSlow104x212Style, source.SubBattery)
	MonoFast104x212BatteryStyle      = subOf(MonoFast104x212Style, source.SubBattery)
	GrayscaleSlow104x212BatteryStyle = subOf(GrayscaleSlow104x212Style, source.SubBattery)
	GrayscaleFast104x212BatteryStyle = subOf(GrayscaleFast104x212Style, source.SubBattery)
	ColorSlow104x212BatteryStyle     = subOf(ColorSlow104x212Style, source.SubBattery)
	ColorFast104x212BatteryStyle     = subOf(ColorFast104x212Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow104x212RailsStyle      = subOf(MonoSlow104x212Style, source.SubRails)
	MonoFast104x212RailsStyle      = subOf(MonoFast104x212Style, source.SubRails)
	GrayscaleSlow104x212RailsStyle = subOf(GrayscaleSlow104x212Style, source.SubRails)
	GrayscaleFast104x212RailsStyle = subOf(GrayscaleFast104x212Style, source.SubRails)
	ColorSlow104x212RailsStyle     = subOf(ColorSlow104x212Style, source.SubRails)
	ColorFast104x212RailsStyle     = subOf(ColorFast104x212Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow104x212EventsStyle      = subOf(MonoSlow104x212Style, source.SubEvents)
	MonoFast104x212EventsStyle      = subOf(MonoFast104x212Style, source.SubEvents)
	GrayscaleSlow104x212EventsStyle = subOf(GrayscaleSlow104x212Style, source.SubEvents)
	GrayscaleFast104x212EventsStyle = subOf(GrayscaleFast104x212Style, source.SubEvents)
	ColorSlow104x212EventsStyle     = subOf(ColorSlow104x212Style, source.SubEvents)
	ColorFast104x212EventsStyle     = subOf(ColorFast104x212Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow104x212USBStyle      = subOf(MonoSlow104x212Style, source.SubUSB)
	MonoFast104x212USBStyle      = subOf(MonoFast104x212Style, source.SubUSB)
	GrayscaleSlow104x212USBStyle = subOf(GrayscaleSlow104x212Style, source.SubUSB)
	GrayscaleFast104x212USBStyle = subOf(GrayscaleFast104x212Style, source.SubUSB)
	ColorSlow104x212USBStyle     = subOf(ColorSlow104x212Style, source.SubUSB)
	ColorFast104x212USBStyle     = subOf(ColorFast104x212Style, source.SubUSB)
)
