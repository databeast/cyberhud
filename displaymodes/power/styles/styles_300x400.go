package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 300x400 panels.

var (
	MonoSlow300x400Style      = def{id: style.ID{Cap: style.MonoSlow, W: 300, H: 400}}
	MonoFast300x400Style      = def{id: style.ID{Cap: style.MonoFast, W: 300, H: 400}}
	GrayscaleSlow300x400Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400}}
	GrayscaleFast300x400Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400}}
	ColorSlow300x400Style     = def{id: style.ID{Cap: style.ColorSlow, W: 300, H: 400}}
	ColorFast300x400Style     = def{id: style.ID{Cap: style.ColorFast, W: 300, H: 400}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow300x400BatteryStyle      = subOf(MonoSlow300x400Style, source.SubBattery)
	MonoFast300x400BatteryStyle      = subOf(MonoFast300x400Style, source.SubBattery)
	GrayscaleSlow300x400BatteryStyle = subOf(GrayscaleSlow300x400Style, source.SubBattery)
	GrayscaleFast300x400BatteryStyle = subOf(GrayscaleFast300x400Style, source.SubBattery)
	ColorSlow300x400BatteryStyle     = subOf(ColorSlow300x400Style, source.SubBattery)
	ColorFast300x400BatteryStyle     = subOf(ColorFast300x400Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow300x400RailsStyle      = subOf(MonoSlow300x400Style, source.SubRails)
	MonoFast300x400RailsStyle      = subOf(MonoFast300x400Style, source.SubRails)
	GrayscaleSlow300x400RailsStyle = subOf(GrayscaleSlow300x400Style, source.SubRails)
	GrayscaleFast300x400RailsStyle = subOf(GrayscaleFast300x400Style, source.SubRails)
	ColorSlow300x400RailsStyle     = subOf(ColorSlow300x400Style, source.SubRails)
	ColorFast300x400RailsStyle     = subOf(ColorFast300x400Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow300x400EventsStyle      = subOf(MonoSlow300x400Style, source.SubEvents)
	MonoFast300x400EventsStyle      = subOf(MonoFast300x400Style, source.SubEvents)
	GrayscaleSlow300x400EventsStyle = subOf(GrayscaleSlow300x400Style, source.SubEvents)
	GrayscaleFast300x400EventsStyle = subOf(GrayscaleFast300x400Style, source.SubEvents)
	ColorSlow300x400EventsStyle     = subOf(ColorSlow300x400Style, source.SubEvents)
	ColorFast300x400EventsStyle     = subOf(ColorFast300x400Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow300x400USBStyle      = subOf(MonoSlow300x400Style, source.SubUSB)
	MonoFast300x400USBStyle      = subOf(MonoFast300x400Style, source.SubUSB)
	GrayscaleSlow300x400USBStyle = subOf(GrayscaleSlow300x400Style, source.SubUSB)
	GrayscaleFast300x400USBStyle = subOf(GrayscaleFast300x400Style, source.SubUSB)
	ColorSlow300x400USBStyle     = subOf(ColorSlow300x400Style, source.SubUSB)
	ColorFast300x400USBStyle     = subOf(ColorFast300x400Style, source.SubUSB)
)
