package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 200x200 panels.

var (
	MonoSlow200x200Style      = def{id: style.ID{Cap: style.MonoSlow, W: 200, H: 200}}
	MonoFast200x200Style      = def{id: style.ID{Cap: style.MonoFast, W: 200, H: 200}}
	GrayscaleSlow200x200Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200}}
	GrayscaleFast200x200Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200}}
	ColorSlow200x200Style     = def{id: style.ID{Cap: style.ColorSlow, W: 200, H: 200}}
	ColorFast200x200Style     = def{id: style.ID{Cap: style.ColorFast, W: 200, H: 200}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow200x200BatteryStyle      = subOf(MonoSlow200x200Style, source.SubBattery)
	MonoFast200x200BatteryStyle      = subOf(MonoFast200x200Style, source.SubBattery)
	GrayscaleSlow200x200BatteryStyle = subOf(GrayscaleSlow200x200Style, source.SubBattery)
	GrayscaleFast200x200BatteryStyle = subOf(GrayscaleFast200x200Style, source.SubBattery)
	ColorSlow200x200BatteryStyle     = subOf(ColorSlow200x200Style, source.SubBattery)
	ColorFast200x200BatteryStyle     = subOf(ColorFast200x200Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow200x200RailsStyle      = subOf(MonoSlow200x200Style, source.SubRails)
	MonoFast200x200RailsStyle      = subOf(MonoFast200x200Style, source.SubRails)
	GrayscaleSlow200x200RailsStyle = subOf(GrayscaleSlow200x200Style, source.SubRails)
	GrayscaleFast200x200RailsStyle = subOf(GrayscaleFast200x200Style, source.SubRails)
	ColorSlow200x200RailsStyle     = subOf(ColorSlow200x200Style, source.SubRails)
	ColorFast200x200RailsStyle     = subOf(ColorFast200x200Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow200x200EventsStyle      = subOf(MonoSlow200x200Style, source.SubEvents)
	MonoFast200x200EventsStyle      = subOf(MonoFast200x200Style, source.SubEvents)
	GrayscaleSlow200x200EventsStyle = subOf(GrayscaleSlow200x200Style, source.SubEvents)
	GrayscaleFast200x200EventsStyle = subOf(GrayscaleFast200x200Style, source.SubEvents)
	ColorSlow200x200EventsStyle     = subOf(ColorSlow200x200Style, source.SubEvents)
	ColorFast200x200EventsStyle     = subOf(ColorFast200x200Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow200x200USBStyle      = subOf(MonoSlow200x200Style, source.SubUSB)
	MonoFast200x200USBStyle      = subOf(MonoFast200x200Style, source.SubUSB)
	GrayscaleSlow200x200USBStyle = subOf(GrayscaleSlow200x200Style, source.SubUSB)
	GrayscaleFast200x200USBStyle = subOf(GrayscaleFast200x200Style, source.SubUSB)
	ColorSlow200x200USBStyle     = subOf(ColorSlow200x200Style, source.SubUSB)
	ColorFast200x200USBStyle     = subOf(ColorFast200x200Style, source.SubUSB)
)
