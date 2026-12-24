package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 128x128 panels.

var (
	MonoSlow128x128Style      = def{id: style.ID{Cap: style.MonoSlow, W: 128, H: 128}}
	MonoFast128x128Style      = def{id: style.ID{Cap: style.MonoFast, W: 128, H: 128}}
	GrayscaleSlow128x128Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128}}
	GrayscaleFast128x128Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128}}
	ColorSlow128x128Style     = def{id: style.ID{Cap: style.ColorSlow, W: 128, H: 128}}
	ColorFast128x128Style     = def{id: style.ID{Cap: style.ColorFast, W: 128, H: 128}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow128x128BatteryStyle      = subOf(MonoSlow128x128Style, source.SubBattery)
	MonoFast128x128BatteryStyle      = subOf(MonoFast128x128Style, source.SubBattery)
	GrayscaleSlow128x128BatteryStyle = subOf(GrayscaleSlow128x128Style, source.SubBattery)
	GrayscaleFast128x128BatteryStyle = subOf(GrayscaleFast128x128Style, source.SubBattery)
	ColorSlow128x128BatteryStyle     = subOf(ColorSlow128x128Style, source.SubBattery)
	ColorFast128x128BatteryStyle     = subOf(ColorFast128x128Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow128x128RailsStyle      = subOf(MonoSlow128x128Style, source.SubRails)
	MonoFast128x128RailsStyle      = subOf(MonoFast128x128Style, source.SubRails)
	GrayscaleSlow128x128RailsStyle = subOf(GrayscaleSlow128x128Style, source.SubRails)
	GrayscaleFast128x128RailsStyle = subOf(GrayscaleFast128x128Style, source.SubRails)
	ColorSlow128x128RailsStyle     = subOf(ColorSlow128x128Style, source.SubRails)
	ColorFast128x128RailsStyle     = subOf(ColorFast128x128Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow128x128EventsStyle      = subOf(MonoSlow128x128Style, source.SubEvents)
	MonoFast128x128EventsStyle      = subOf(MonoFast128x128Style, source.SubEvents)
	GrayscaleSlow128x128EventsStyle = subOf(GrayscaleSlow128x128Style, source.SubEvents)
	GrayscaleFast128x128EventsStyle = subOf(GrayscaleFast128x128Style, source.SubEvents)
	ColorSlow128x128EventsStyle     = subOf(ColorSlow128x128Style, source.SubEvents)
	ColorFast128x128EventsStyle     = subOf(ColorFast128x128Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow128x128USBStyle      = subOf(MonoSlow128x128Style, source.SubUSB)
	MonoFast128x128USBStyle      = subOf(MonoFast128x128Style, source.SubUSB)
	GrayscaleSlow128x128USBStyle = subOf(GrayscaleSlow128x128Style, source.SubUSB)
	GrayscaleFast128x128USBStyle = subOf(GrayscaleFast128x128Style, source.SubUSB)
	ColorSlow128x128USBStyle     = subOf(ColorSlow128x128Style, source.SubUSB)
	ColorFast128x128USBStyle     = subOf(ColorFast128x128Style, source.SubUSB)
)
