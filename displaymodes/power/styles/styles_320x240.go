package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 320x240 panels.

var (
	MonoSlow320x240Style      = def{id: style.ID{Cap: style.MonoSlow, W: 320, H: 240}}
	MonoFast320x240Style      = def{id: style.ID{Cap: style.MonoFast, W: 320, H: 240}}
	GrayscaleSlow320x240Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240}}
	GrayscaleFast320x240Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240}}
	ColorSlow320x240Style     = def{id: style.ID{Cap: style.ColorSlow, W: 320, H: 240}}
	ColorFast320x240Style     = def{id: style.ID{Cap: style.ColorFast, W: 320, H: 240}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow320x240BatteryStyle      = subOf(MonoSlow320x240Style, source.SubBattery)
	MonoFast320x240BatteryStyle      = subOf(MonoFast320x240Style, source.SubBattery)
	GrayscaleSlow320x240BatteryStyle = subOf(GrayscaleSlow320x240Style, source.SubBattery)
	GrayscaleFast320x240BatteryStyle = subOf(GrayscaleFast320x240Style, source.SubBattery)
	ColorSlow320x240BatteryStyle     = subOf(ColorSlow320x240Style, source.SubBattery)
	ColorFast320x240BatteryStyle     = subOf(ColorFast320x240Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow320x240RailsStyle      = subOf(MonoSlow320x240Style, source.SubRails)
	MonoFast320x240RailsStyle      = subOf(MonoFast320x240Style, source.SubRails)
	GrayscaleSlow320x240RailsStyle = subOf(GrayscaleSlow320x240Style, source.SubRails)
	GrayscaleFast320x240RailsStyle = subOf(GrayscaleFast320x240Style, source.SubRails)
	ColorSlow320x240RailsStyle     = subOf(ColorSlow320x240Style, source.SubRails)
	ColorFast320x240RailsStyle     = subOf(ColorFast320x240Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow320x240EventsStyle      = subOf(MonoSlow320x240Style, source.SubEvents)
	MonoFast320x240EventsStyle      = subOf(MonoFast320x240Style, source.SubEvents)
	GrayscaleSlow320x240EventsStyle = subOf(GrayscaleSlow320x240Style, source.SubEvents)
	GrayscaleFast320x240EventsStyle = subOf(GrayscaleFast320x240Style, source.SubEvents)
	ColorSlow320x240EventsStyle     = subOf(ColorSlow320x240Style, source.SubEvents)
	ColorFast320x240EventsStyle     = subOf(ColorFast320x240Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow320x240USBStyle      = subOf(MonoSlow320x240Style, source.SubUSB)
	MonoFast320x240USBStyle      = subOf(MonoFast320x240Style, source.SubUSB)
	GrayscaleSlow320x240USBStyle = subOf(GrayscaleSlow320x240Style, source.SubUSB)
	GrayscaleFast320x240USBStyle = subOf(GrayscaleFast320x240Style, source.SubUSB)
	ColorSlow320x240USBStyle     = subOf(ColorSlow320x240Style, source.SubUSB)
	ColorFast320x240USBStyle     = subOf(ColorFast320x240Style, source.SubUSB)
)
