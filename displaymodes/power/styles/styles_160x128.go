package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 160x128 panels.

var (
	MonoSlow160x128Style      = def{id: style.ID{Cap: style.MonoSlow, W: 160, H: 128}}
	MonoFast160x128Style      = def{id: style.ID{Cap: style.MonoFast, W: 160, H: 128}}
	GrayscaleSlow160x128Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128}}
	GrayscaleFast160x128Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128}}
	ColorSlow160x128Style     = def{id: style.ID{Cap: style.ColorSlow, W: 160, H: 128}}
	ColorFast160x128Style     = def{id: style.ID{Cap: style.ColorFast, W: 160, H: 128}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow160x128BatteryStyle      = subOf(MonoSlow160x128Style, source.SubBattery)
	MonoFast160x128BatteryStyle      = subOf(MonoFast160x128Style, source.SubBattery)
	GrayscaleSlow160x128BatteryStyle = subOf(GrayscaleSlow160x128Style, source.SubBattery)
	GrayscaleFast160x128BatteryStyle = subOf(GrayscaleFast160x128Style, source.SubBattery)
	ColorSlow160x128BatteryStyle     = subOf(ColorSlow160x128Style, source.SubBattery)
	ColorFast160x128BatteryStyle     = subOf(ColorFast160x128Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow160x128RailsStyle      = subOf(MonoSlow160x128Style, source.SubRails)
	MonoFast160x128RailsStyle      = subOf(MonoFast160x128Style, source.SubRails)
	GrayscaleSlow160x128RailsStyle = subOf(GrayscaleSlow160x128Style, source.SubRails)
	GrayscaleFast160x128RailsStyle = subOf(GrayscaleFast160x128Style, source.SubRails)
	ColorSlow160x128RailsStyle     = subOf(ColorSlow160x128Style, source.SubRails)
	ColorFast160x128RailsStyle     = subOf(ColorFast160x128Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow160x128EventsStyle      = subOf(MonoSlow160x128Style, source.SubEvents)
	MonoFast160x128EventsStyle      = subOf(MonoFast160x128Style, source.SubEvents)
	GrayscaleSlow160x128EventsStyle = subOf(GrayscaleSlow160x128Style, source.SubEvents)
	GrayscaleFast160x128EventsStyle = subOf(GrayscaleFast160x128Style, source.SubEvents)
	ColorSlow160x128EventsStyle     = subOf(ColorSlow160x128Style, source.SubEvents)
	ColorFast160x128EventsStyle     = subOf(ColorFast160x128Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow160x128USBStyle      = subOf(MonoSlow160x128Style, source.SubUSB)
	MonoFast160x128USBStyle      = subOf(MonoFast160x128Style, source.SubUSB)
	GrayscaleSlow160x128USBStyle = subOf(GrayscaleSlow160x128Style, source.SubUSB)
	GrayscaleFast160x128USBStyle = subOf(GrayscaleFast160x128Style, source.SubUSB)
	ColorSlow160x128USBStyle     = subOf(ColorSlow160x128Style, source.SubUSB)
	ColorFast160x128USBStyle     = subOf(ColorFast160x128Style, source.SubUSB)
)
