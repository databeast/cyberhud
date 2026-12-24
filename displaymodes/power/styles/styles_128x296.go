package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 128x296 panels.

var (
	MonoSlow128x296Style      = def{id: style.ID{Cap: style.MonoSlow, W: 128, H: 296}}
	MonoFast128x296Style      = def{id: style.ID{Cap: style.MonoFast, W: 128, H: 296}}
	GrayscaleSlow128x296Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296}}
	GrayscaleFast128x296Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296}}
	ColorSlow128x296Style     = def{id: style.ID{Cap: style.ColorSlow, W: 128, H: 296}}
	ColorFast128x296Style     = def{id: style.ID{Cap: style.ColorFast, W: 128, H: 296}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow128x296BatteryStyle      = subOf(MonoSlow128x296Style, source.SubBattery)
	MonoFast128x296BatteryStyle      = subOf(MonoFast128x296Style, source.SubBattery)
	GrayscaleSlow128x296BatteryStyle = subOf(GrayscaleSlow128x296Style, source.SubBattery)
	GrayscaleFast128x296BatteryStyle = subOf(GrayscaleFast128x296Style, source.SubBattery)
	ColorSlow128x296BatteryStyle     = subOf(ColorSlow128x296Style, source.SubBattery)
	ColorFast128x296BatteryStyle     = subOf(ColorFast128x296Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow128x296RailsStyle      = subOf(MonoSlow128x296Style, source.SubRails)
	MonoFast128x296RailsStyle      = subOf(MonoFast128x296Style, source.SubRails)
	GrayscaleSlow128x296RailsStyle = subOf(GrayscaleSlow128x296Style, source.SubRails)
	GrayscaleFast128x296RailsStyle = subOf(GrayscaleFast128x296Style, source.SubRails)
	ColorSlow128x296RailsStyle     = subOf(ColorSlow128x296Style, source.SubRails)
	ColorFast128x296RailsStyle     = subOf(ColorFast128x296Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow128x296EventsStyle      = subOf(MonoSlow128x296Style, source.SubEvents)
	MonoFast128x296EventsStyle      = subOf(MonoFast128x296Style, source.SubEvents)
	GrayscaleSlow128x296EventsStyle = subOf(GrayscaleSlow128x296Style, source.SubEvents)
	GrayscaleFast128x296EventsStyle = subOf(GrayscaleFast128x296Style, source.SubEvents)
	ColorSlow128x296EventsStyle     = subOf(ColorSlow128x296Style, source.SubEvents)
	ColorFast128x296EventsStyle     = subOf(ColorFast128x296Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow128x296USBStyle      = subOf(MonoSlow128x296Style, source.SubUSB)
	MonoFast128x296USBStyle      = subOf(MonoFast128x296Style, source.SubUSB)
	GrayscaleSlow128x296USBStyle = subOf(GrayscaleSlow128x296Style, source.SubUSB)
	GrayscaleFast128x296USBStyle = subOf(GrayscaleFast128x296Style, source.SubUSB)
	ColorSlow128x296USBStyle     = subOf(ColorSlow128x296Style, source.SubUSB)
	ColorFast128x296USBStyle     = subOf(ColorFast128x296Style, source.SubUSB)
)
