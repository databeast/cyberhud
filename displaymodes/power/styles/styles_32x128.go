package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 32x128 panels.

var (
	MonoSlow32x128Style      = def{id: style.ID{Cap: style.MonoSlow, W: 32, H: 128}}
	MonoFast32x128Style      = def{id: style.ID{Cap: style.MonoFast, W: 32, H: 128}}
	GrayscaleSlow32x128Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128}}
	GrayscaleFast32x128Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128}}
	ColorSlow32x128Style     = def{id: style.ID{Cap: style.ColorSlow, W: 32, H: 128}}
	ColorFast32x128Style     = def{id: style.ID{Cap: style.ColorFast, W: 32, H: 128}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow32x128BatteryStyle      = subOf(MonoSlow32x128Style, source.SubBattery)
	MonoFast32x128BatteryStyle      = subOf(MonoFast32x128Style, source.SubBattery)
	GrayscaleSlow32x128BatteryStyle = subOf(GrayscaleSlow32x128Style, source.SubBattery)
	GrayscaleFast32x128BatteryStyle = subOf(GrayscaleFast32x128Style, source.SubBattery)
	ColorSlow32x128BatteryStyle     = subOf(ColorSlow32x128Style, source.SubBattery)
	ColorFast32x128BatteryStyle     = subOf(ColorFast32x128Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow32x128RailsStyle      = subOf(MonoSlow32x128Style, source.SubRails)
	MonoFast32x128RailsStyle      = subOf(MonoFast32x128Style, source.SubRails)
	GrayscaleSlow32x128RailsStyle = subOf(GrayscaleSlow32x128Style, source.SubRails)
	GrayscaleFast32x128RailsStyle = subOf(GrayscaleFast32x128Style, source.SubRails)
	ColorSlow32x128RailsStyle     = subOf(ColorSlow32x128Style, source.SubRails)
	ColorFast32x128RailsStyle     = subOf(ColorFast32x128Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow32x128EventsStyle      = subOf(MonoSlow32x128Style, source.SubEvents)
	MonoFast32x128EventsStyle      = subOf(MonoFast32x128Style, source.SubEvents)
	GrayscaleSlow32x128EventsStyle = subOf(GrayscaleSlow32x128Style, source.SubEvents)
	GrayscaleFast32x128EventsStyle = subOf(GrayscaleFast32x128Style, source.SubEvents)
	ColorSlow32x128EventsStyle     = subOf(ColorSlow32x128Style, source.SubEvents)
	ColorFast32x128EventsStyle     = subOf(ColorFast32x128Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow32x128USBStyle      = subOf(MonoSlow32x128Style, source.SubUSB)
	MonoFast32x128USBStyle      = subOf(MonoFast32x128Style, source.SubUSB)
	GrayscaleSlow32x128USBStyle = subOf(GrayscaleSlow32x128Style, source.SubUSB)
	GrayscaleFast32x128USBStyle = subOf(GrayscaleFast32x128Style, source.SubUSB)
	ColorSlow32x128USBStyle     = subOf(ColorSlow32x128Style, source.SubUSB)
	ColorFast32x128USBStyle     = subOf(ColorFast32x128Style, source.SubUSB)
)
