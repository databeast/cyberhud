package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 80x160 panels.

var (
	MonoSlow80x160Style      = def{id: style.ID{Cap: style.MonoSlow, W: 80, H: 160}}
	MonoFast80x160Style      = def{id: style.ID{Cap: style.MonoFast, W: 80, H: 160}}
	GrayscaleSlow80x160Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160}}
	GrayscaleFast80x160Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160}}
	ColorSlow80x160Style     = def{id: style.ID{Cap: style.ColorSlow, W: 80, H: 160}}
	ColorFast80x160Style     = def{id: style.ID{Cap: style.ColorFast, W: 80, H: 160}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow80x160BatteryStyle      = subOf(MonoSlow80x160Style, source.SubBattery)
	MonoFast80x160BatteryStyle      = subOf(MonoFast80x160Style, source.SubBattery)
	GrayscaleSlow80x160BatteryStyle = subOf(GrayscaleSlow80x160Style, source.SubBattery)
	GrayscaleFast80x160BatteryStyle = subOf(GrayscaleFast80x160Style, source.SubBattery)
	ColorSlow80x160BatteryStyle     = subOf(ColorSlow80x160Style, source.SubBattery)
	ColorFast80x160BatteryStyle     = subOf(ColorFast80x160Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow80x160RailsStyle      = subOf(MonoSlow80x160Style, source.SubRails)
	MonoFast80x160RailsStyle      = subOf(MonoFast80x160Style, source.SubRails)
	GrayscaleSlow80x160RailsStyle = subOf(GrayscaleSlow80x160Style, source.SubRails)
	GrayscaleFast80x160RailsStyle = subOf(GrayscaleFast80x160Style, source.SubRails)
	ColorSlow80x160RailsStyle     = subOf(ColorSlow80x160Style, source.SubRails)
	ColorFast80x160RailsStyle     = subOf(ColorFast80x160Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow80x160EventsStyle      = subOf(MonoSlow80x160Style, source.SubEvents)
	MonoFast80x160EventsStyle      = subOf(MonoFast80x160Style, source.SubEvents)
	GrayscaleSlow80x160EventsStyle = subOf(GrayscaleSlow80x160Style, source.SubEvents)
	GrayscaleFast80x160EventsStyle = subOf(GrayscaleFast80x160Style, source.SubEvents)
	ColorSlow80x160EventsStyle     = subOf(ColorSlow80x160Style, source.SubEvents)
	ColorFast80x160EventsStyle     = subOf(ColorFast80x160Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow80x160USBStyle      = subOf(MonoSlow80x160Style, source.SubUSB)
	MonoFast80x160USBStyle      = subOf(MonoFast80x160Style, source.SubUSB)
	GrayscaleSlow80x160USBStyle = subOf(GrayscaleSlow80x160Style, source.SubUSB)
	GrayscaleFast80x160USBStyle = subOf(GrayscaleFast80x160Style, source.SubUSB)
	ColorSlow80x160USBStyle     = subOf(ColorSlow80x160Style, source.SubUSB)
	ColorFast80x160USBStyle     = subOf(ColorFast80x160Style, source.SubUSB)
)
