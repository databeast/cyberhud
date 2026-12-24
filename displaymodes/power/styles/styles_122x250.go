package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 122x250 panels.

var (
	MonoSlow122x250Style      = def{id: style.ID{Cap: style.MonoSlow, W: 122, H: 250}}
	MonoFast122x250Style      = def{id: style.ID{Cap: style.MonoFast, W: 122, H: 250}}
	GrayscaleSlow122x250Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250}}
	GrayscaleFast122x250Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250}}
	ColorSlow122x250Style     = def{id: style.ID{Cap: style.ColorSlow, W: 122, H: 250}}
	ColorFast122x250Style     = def{id: style.ID{Cap: style.ColorFast, W: 122, H: 250}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow122x250BatteryStyle      = subOf(MonoSlow122x250Style, source.SubBattery)
	MonoFast122x250BatteryStyle      = subOf(MonoFast122x250Style, source.SubBattery)
	GrayscaleSlow122x250BatteryStyle = subOf(GrayscaleSlow122x250Style, source.SubBattery)
	GrayscaleFast122x250BatteryStyle = subOf(GrayscaleFast122x250Style, source.SubBattery)
	ColorSlow122x250BatteryStyle     = subOf(ColorSlow122x250Style, source.SubBattery)
	ColorFast122x250BatteryStyle     = subOf(ColorFast122x250Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow122x250RailsStyle      = subOf(MonoSlow122x250Style, source.SubRails)
	MonoFast122x250RailsStyle      = subOf(MonoFast122x250Style, source.SubRails)
	GrayscaleSlow122x250RailsStyle = subOf(GrayscaleSlow122x250Style, source.SubRails)
	GrayscaleFast122x250RailsStyle = subOf(GrayscaleFast122x250Style, source.SubRails)
	ColorSlow122x250RailsStyle     = subOf(ColorSlow122x250Style, source.SubRails)
	ColorFast122x250RailsStyle     = subOf(ColorFast122x250Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow122x250EventsStyle      = subOf(MonoSlow122x250Style, source.SubEvents)
	MonoFast122x250EventsStyle      = subOf(MonoFast122x250Style, source.SubEvents)
	GrayscaleSlow122x250EventsStyle = subOf(GrayscaleSlow122x250Style, source.SubEvents)
	GrayscaleFast122x250EventsStyle = subOf(GrayscaleFast122x250Style, source.SubEvents)
	ColorSlow122x250EventsStyle     = subOf(ColorSlow122x250Style, source.SubEvents)
	ColorFast122x250EventsStyle     = subOf(ColorFast122x250Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow122x250USBStyle      = subOf(MonoSlow122x250Style, source.SubUSB)
	MonoFast122x250USBStyle      = subOf(MonoFast122x250Style, source.SubUSB)
	GrayscaleSlow122x250USBStyle = subOf(GrayscaleSlow122x250Style, source.SubUSB)
	GrayscaleFast122x250USBStyle = subOf(GrayscaleFast122x250Style, source.SubUSB)
	ColorSlow122x250USBStyle     = subOf(ColorSlow122x250Style, source.SubUSB)
	ColorFast122x250USBStyle     = subOf(ColorFast122x250Style, source.SubUSB)
)
