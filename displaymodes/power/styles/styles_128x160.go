package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 128x160 panels.

var (
	MonoSlow128x160Style      = def{id: style.ID{Cap: style.MonoSlow, W: 128, H: 160}}
	MonoFast128x160Style      = def{id: style.ID{Cap: style.MonoFast, W: 128, H: 160}}
	GrayscaleSlow128x160Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160}}
	GrayscaleFast128x160Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160}}
	ColorSlow128x160Style     = def{id: style.ID{Cap: style.ColorSlow, W: 128, H: 160}}
	ColorFast128x160Style     = def{id: style.ID{Cap: style.ColorFast, W: 128, H: 160}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow128x160BatteryStyle      = subOf(MonoSlow128x160Style, source.SubBattery)
	MonoFast128x160BatteryStyle      = subOf(MonoFast128x160Style, source.SubBattery)
	GrayscaleSlow128x160BatteryStyle = subOf(GrayscaleSlow128x160Style, source.SubBattery)
	GrayscaleFast128x160BatteryStyle = subOf(GrayscaleFast128x160Style, source.SubBattery)
	ColorSlow128x160BatteryStyle     = subOf(ColorSlow128x160Style, source.SubBattery)
	ColorFast128x160BatteryStyle     = subOf(ColorFast128x160Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow128x160RailsStyle      = subOf(MonoSlow128x160Style, source.SubRails)
	MonoFast128x160RailsStyle      = subOf(MonoFast128x160Style, source.SubRails)
	GrayscaleSlow128x160RailsStyle = subOf(GrayscaleSlow128x160Style, source.SubRails)
	GrayscaleFast128x160RailsStyle = subOf(GrayscaleFast128x160Style, source.SubRails)
	ColorSlow128x160RailsStyle     = subOf(ColorSlow128x160Style, source.SubRails)
	ColorFast128x160RailsStyle     = subOf(ColorFast128x160Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow128x160EventsStyle      = subOf(MonoSlow128x160Style, source.SubEvents)
	MonoFast128x160EventsStyle      = subOf(MonoFast128x160Style, source.SubEvents)
	GrayscaleSlow128x160EventsStyle = subOf(GrayscaleSlow128x160Style, source.SubEvents)
	GrayscaleFast128x160EventsStyle = subOf(GrayscaleFast128x160Style, source.SubEvents)
	ColorSlow128x160EventsStyle     = subOf(ColorSlow128x160Style, source.SubEvents)
	ColorFast128x160EventsStyle     = subOf(ColorFast128x160Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow128x160USBStyle      = subOf(MonoSlow128x160Style, source.SubUSB)
	MonoFast128x160USBStyle      = subOf(MonoFast128x160Style, source.SubUSB)
	GrayscaleSlow128x160USBStyle = subOf(GrayscaleSlow128x160Style, source.SubUSB)
	GrayscaleFast128x160USBStyle = subOf(GrayscaleFast128x160Style, source.SubUSB)
	ColorSlow128x160USBStyle     = subOf(ColorSlow128x160Style, source.SubUSB)
	ColorFast128x160USBStyle     = subOf(ColorFast128x160Style, source.SubUSB)
)
