package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 128x32 panels.

var (
	MonoSlow128x32Style      = def{id: style.ID{Cap: style.MonoSlow, W: 128, H: 32}}
	MonoFast128x32Style      = def{id: style.ID{Cap: style.MonoFast, W: 128, H: 32}}
	GrayscaleSlow128x32Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32}}
	GrayscaleFast128x32Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32}}
	ColorSlow128x32Style     = def{id: style.ID{Cap: style.ColorSlow, W: 128, H: 32}}
	ColorFast128x32Style     = def{id: style.ID{Cap: style.ColorFast, W: 128, H: 32}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow128x32BatteryStyle      = subOf(MonoSlow128x32Style, source.SubBattery)
	MonoFast128x32BatteryStyle      = subOf(MonoFast128x32Style, source.SubBattery)
	GrayscaleSlow128x32BatteryStyle = subOf(GrayscaleSlow128x32Style, source.SubBattery)
	GrayscaleFast128x32BatteryStyle = subOf(GrayscaleFast128x32Style, source.SubBattery)
	ColorSlow128x32BatteryStyle     = subOf(ColorSlow128x32Style, source.SubBattery)
	ColorFast128x32BatteryStyle     = subOf(ColorFast128x32Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow128x32RailsStyle      = subOf(MonoSlow128x32Style, source.SubRails)
	MonoFast128x32RailsStyle      = subOf(MonoFast128x32Style, source.SubRails)
	GrayscaleSlow128x32RailsStyle = subOf(GrayscaleSlow128x32Style, source.SubRails)
	GrayscaleFast128x32RailsStyle = subOf(GrayscaleFast128x32Style, source.SubRails)
	ColorSlow128x32RailsStyle     = subOf(ColorSlow128x32Style, source.SubRails)
	ColorFast128x32RailsStyle     = subOf(ColorFast128x32Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow128x32EventsStyle      = subOf(MonoSlow128x32Style, source.SubEvents)
	MonoFast128x32EventsStyle      = subOf(MonoFast128x32Style, source.SubEvents)
	GrayscaleSlow128x32EventsStyle = subOf(GrayscaleSlow128x32Style, source.SubEvents)
	GrayscaleFast128x32EventsStyle = subOf(GrayscaleFast128x32Style, source.SubEvents)
	ColorSlow128x32EventsStyle     = subOf(ColorSlow128x32Style, source.SubEvents)
	ColorFast128x32EventsStyle     = subOf(ColorFast128x32Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow128x32USBStyle      = subOf(MonoSlow128x32Style, source.SubUSB)
	MonoFast128x32USBStyle      = subOf(MonoFast128x32Style, source.SubUSB)
	GrayscaleSlow128x32USBStyle = subOf(GrayscaleSlow128x32Style, source.SubUSB)
	GrayscaleFast128x32USBStyle = subOf(GrayscaleFast128x32Style, source.SubUSB)
	ColorSlow128x32USBStyle     = subOf(ColorSlow128x32Style, source.SubUSB)
	ColorFast128x32USBStyle     = subOf(ColorFast128x32Style, source.SubUSB)
)
