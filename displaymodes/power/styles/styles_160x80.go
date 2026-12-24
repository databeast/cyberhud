package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 160x80 panels.

var (
	MonoSlow160x80Style      = def{id: style.ID{Cap: style.MonoSlow, W: 160, H: 80}}
	MonoFast160x80Style      = def{id: style.ID{Cap: style.MonoFast, W: 160, H: 80}}
	GrayscaleSlow160x80Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80}}
	GrayscaleFast160x80Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80}}
	ColorSlow160x80Style     = def{id: style.ID{Cap: style.ColorSlow, W: 160, H: 80}}
	ColorFast160x80Style     = def{id: style.ID{Cap: style.ColorFast, W: 160, H: 80}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow160x80BatteryStyle      = subOf(MonoSlow160x80Style, source.SubBattery)
	MonoFast160x80BatteryStyle      = subOf(MonoFast160x80Style, source.SubBattery)
	GrayscaleSlow160x80BatteryStyle = subOf(GrayscaleSlow160x80Style, source.SubBattery)
	GrayscaleFast160x80BatteryStyle = subOf(GrayscaleFast160x80Style, source.SubBattery)
	ColorSlow160x80BatteryStyle     = subOf(ColorSlow160x80Style, source.SubBattery)
	ColorFast160x80BatteryStyle     = subOf(ColorFast160x80Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow160x80RailsStyle      = subOf(MonoSlow160x80Style, source.SubRails)
	MonoFast160x80RailsStyle      = subOf(MonoFast160x80Style, source.SubRails)
	GrayscaleSlow160x80RailsStyle = subOf(GrayscaleSlow160x80Style, source.SubRails)
	GrayscaleFast160x80RailsStyle = subOf(GrayscaleFast160x80Style, source.SubRails)
	ColorSlow160x80RailsStyle     = subOf(ColorSlow160x80Style, source.SubRails)
	ColorFast160x80RailsStyle     = subOf(ColorFast160x80Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow160x80EventsStyle      = subOf(MonoSlow160x80Style, source.SubEvents)
	MonoFast160x80EventsStyle      = subOf(MonoFast160x80Style, source.SubEvents)
	GrayscaleSlow160x80EventsStyle = subOf(GrayscaleSlow160x80Style, source.SubEvents)
	GrayscaleFast160x80EventsStyle = subOf(GrayscaleFast160x80Style, source.SubEvents)
	ColorSlow160x80EventsStyle     = subOf(ColorSlow160x80Style, source.SubEvents)
	ColorFast160x80EventsStyle     = subOf(ColorFast160x80Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow160x80USBStyle      = subOf(MonoSlow160x80Style, source.SubUSB)
	MonoFast160x80USBStyle      = subOf(MonoFast160x80Style, source.SubUSB)
	GrayscaleSlow160x80USBStyle = subOf(GrayscaleSlow160x80Style, source.SubUSB)
	GrayscaleFast160x80USBStyle = subOf(GrayscaleFast160x80Style, source.SubUSB)
	ColorSlow160x80USBStyle     = subOf(ColorSlow160x80Style, source.SubUSB)
	ColorFast160x80USBStyle     = subOf(ColorFast160x80Style, source.SubUSB)
)
