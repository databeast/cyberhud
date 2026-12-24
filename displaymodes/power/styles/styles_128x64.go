package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 128x64 panels.

var (
	MonoSlow128x64Style      = def{id: style.ID{Cap: style.MonoSlow, W: 128, H: 64}}
	MonoFast128x64Style      = def{id: style.ID{Cap: style.MonoFast, W: 128, H: 64}}
	GrayscaleSlow128x64Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64}}
	GrayscaleFast128x64Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64}}
	ColorSlow128x64Style     = def{id: style.ID{Cap: style.ColorSlow, W: 128, H: 64}}
	ColorFast128x64Style     = def{id: style.ID{Cap: style.ColorFast, W: 128, H: 64}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow128x64BatteryStyle      = subOf(MonoSlow128x64Style, source.SubBattery)
	MonoFast128x64BatteryStyle      = subOf(MonoFast128x64Style, source.SubBattery)
	GrayscaleSlow128x64BatteryStyle = subOf(GrayscaleSlow128x64Style, source.SubBattery)
	GrayscaleFast128x64BatteryStyle = subOf(GrayscaleFast128x64Style, source.SubBattery)
	ColorSlow128x64BatteryStyle     = subOf(ColorSlow128x64Style, source.SubBattery)
	ColorFast128x64BatteryStyle     = subOf(ColorFast128x64Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow128x64RailsStyle      = subOf(MonoSlow128x64Style, source.SubRails)
	MonoFast128x64RailsStyle      = subOf(MonoFast128x64Style, source.SubRails)
	GrayscaleSlow128x64RailsStyle = subOf(GrayscaleSlow128x64Style, source.SubRails)
	GrayscaleFast128x64RailsStyle = subOf(GrayscaleFast128x64Style, source.SubRails)
	ColorSlow128x64RailsStyle     = subOf(ColorSlow128x64Style, source.SubRails)
	ColorFast128x64RailsStyle     = subOf(ColorFast128x64Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow128x64EventsStyle      = subOf(MonoSlow128x64Style, source.SubEvents)
	MonoFast128x64EventsStyle      = subOf(MonoFast128x64Style, source.SubEvents)
	GrayscaleSlow128x64EventsStyle = subOf(GrayscaleSlow128x64Style, source.SubEvents)
	GrayscaleFast128x64EventsStyle = subOf(GrayscaleFast128x64Style, source.SubEvents)
	ColorSlow128x64EventsStyle     = subOf(ColorSlow128x64Style, source.SubEvents)
	ColorFast128x64EventsStyle     = subOf(ColorFast128x64Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow128x64USBStyle      = subOf(MonoSlow128x64Style, source.SubUSB)
	MonoFast128x64USBStyle      = subOf(MonoFast128x64Style, source.SubUSB)
	GrayscaleSlow128x64USBStyle = subOf(GrayscaleSlow128x64Style, source.SubUSB)
	GrayscaleFast128x64USBStyle = subOf(GrayscaleFast128x64Style, source.SubUSB)
	ColorSlow128x64USBStyle     = subOf(ColorSlow128x64Style, source.SubUSB)
	ColorFast128x64USBStyle     = subOf(ColorFast128x64Style, source.SubUSB)
)
