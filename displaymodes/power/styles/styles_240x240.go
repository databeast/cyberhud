package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 240x240 panels.

var (
	MonoSlow240x240Style      = def{id: style.ID{Cap: style.MonoSlow, W: 240, H: 240}}
	MonoFast240x240Style      = def{id: style.ID{Cap: style.MonoFast, W: 240, H: 240}}
	GrayscaleSlow240x240Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240}}
	GrayscaleFast240x240Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240}}
	ColorSlow240x240Style     = def{id: style.ID{Cap: style.ColorSlow, W: 240, H: 240}}
	ColorFast240x240Style     = def{id: style.ID{Cap: style.ColorFast, W: 240, H: 240}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow240x240BatteryStyle      = subOf(MonoSlow240x240Style, source.SubBattery)
	MonoFast240x240BatteryStyle      = subOf(MonoFast240x240Style, source.SubBattery)
	GrayscaleSlow240x240BatteryStyle = subOf(GrayscaleSlow240x240Style, source.SubBattery)
	GrayscaleFast240x240BatteryStyle = subOf(GrayscaleFast240x240Style, source.SubBattery)
	ColorSlow240x240BatteryStyle     = subOf(ColorSlow240x240Style, source.SubBattery)
	ColorFast240x240BatteryStyle     = subOf(ColorFast240x240Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow240x240RailsStyle      = subOf(MonoSlow240x240Style, source.SubRails)
	MonoFast240x240RailsStyle      = subOf(MonoFast240x240Style, source.SubRails)
	GrayscaleSlow240x240RailsStyle = subOf(GrayscaleSlow240x240Style, source.SubRails)
	GrayscaleFast240x240RailsStyle = subOf(GrayscaleFast240x240Style, source.SubRails)
	ColorSlow240x240RailsStyle     = subOf(ColorSlow240x240Style, source.SubRails)
	ColorFast240x240RailsStyle     = subOf(ColorFast240x240Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow240x240EventsStyle      = subOf(MonoSlow240x240Style, source.SubEvents)
	MonoFast240x240EventsStyle      = subOf(MonoFast240x240Style, source.SubEvents)
	GrayscaleSlow240x240EventsStyle = subOf(GrayscaleSlow240x240Style, source.SubEvents)
	GrayscaleFast240x240EventsStyle = subOf(GrayscaleFast240x240Style, source.SubEvents)
	ColorSlow240x240EventsStyle     = subOf(ColorSlow240x240Style, source.SubEvents)
	ColorFast240x240EventsStyle     = subOf(ColorFast240x240Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow240x240USBStyle      = subOf(MonoSlow240x240Style, source.SubUSB)
	MonoFast240x240USBStyle      = subOf(MonoFast240x240Style, source.SubUSB)
	GrayscaleSlow240x240USBStyle = subOf(GrayscaleSlow240x240Style, source.SubUSB)
	GrayscaleFast240x240USBStyle = subOf(GrayscaleFast240x240Style, source.SubUSB)
	ColorSlow240x240USBStyle     = subOf(ColorSlow240x240Style, source.SubUSB)
	ColorFast240x240USBStyle     = subOf(ColorFast240x240Style, source.SubUSB)
)
