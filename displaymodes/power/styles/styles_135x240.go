package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 135x240 panels.

var (
	MonoSlow135x240Style      = def{id: style.ID{Cap: style.MonoSlow, W: 135, H: 240}}
	MonoFast135x240Style      = def{id: style.ID{Cap: style.MonoFast, W: 135, H: 240}}
	GrayscaleSlow135x240Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240}}
	GrayscaleFast135x240Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240}}
	ColorSlow135x240Style     = def{id: style.ID{Cap: style.ColorSlow, W: 135, H: 240}}
	ColorFast135x240Style     = def{id: style.ID{Cap: style.ColorFast, W: 135, H: 240}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow135x240BatteryStyle      = subOf(MonoSlow135x240Style, source.SubBattery)
	MonoFast135x240BatteryStyle      = subOf(MonoFast135x240Style, source.SubBattery)
	GrayscaleSlow135x240BatteryStyle = subOf(GrayscaleSlow135x240Style, source.SubBattery)
	GrayscaleFast135x240BatteryStyle = subOf(GrayscaleFast135x240Style, source.SubBattery)
	ColorSlow135x240BatteryStyle     = subOf(ColorSlow135x240Style, source.SubBattery)
	ColorFast135x240BatteryStyle     = subOf(ColorFast135x240Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow135x240RailsStyle      = subOf(MonoSlow135x240Style, source.SubRails)
	MonoFast135x240RailsStyle      = subOf(MonoFast135x240Style, source.SubRails)
	GrayscaleSlow135x240RailsStyle = subOf(GrayscaleSlow135x240Style, source.SubRails)
	GrayscaleFast135x240RailsStyle = subOf(GrayscaleFast135x240Style, source.SubRails)
	ColorSlow135x240RailsStyle     = subOf(ColorSlow135x240Style, source.SubRails)
	ColorFast135x240RailsStyle     = subOf(ColorFast135x240Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow135x240EventsStyle      = subOf(MonoSlow135x240Style, source.SubEvents)
	MonoFast135x240EventsStyle      = subOf(MonoFast135x240Style, source.SubEvents)
	GrayscaleSlow135x240EventsStyle = subOf(GrayscaleSlow135x240Style, source.SubEvents)
	GrayscaleFast135x240EventsStyle = subOf(GrayscaleFast135x240Style, source.SubEvents)
	ColorSlow135x240EventsStyle     = subOf(ColorSlow135x240Style, source.SubEvents)
	ColorFast135x240EventsStyle     = subOf(ColorFast135x240Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow135x240USBStyle      = subOf(MonoSlow135x240Style, source.SubUSB)
	MonoFast135x240USBStyle      = subOf(MonoFast135x240Style, source.SubUSB)
	GrayscaleSlow135x240USBStyle = subOf(GrayscaleSlow135x240Style, source.SubUSB)
	GrayscaleFast135x240USBStyle = subOf(GrayscaleFast135x240Style, source.SubUSB)
	ColorSlow135x240USBStyle     = subOf(ColorSlow135x240Style, source.SubUSB)
	ColorFast135x240USBStyle     = subOf(ColorFast135x240Style, source.SubUSB)
)
