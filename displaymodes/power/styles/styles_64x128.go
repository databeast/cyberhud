package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 64x128 panels.

var (
	MonoSlow64x128Style      = def{id: style.ID{Cap: style.MonoSlow, W: 64, H: 128}}
	MonoFast64x128Style      = def{id: style.ID{Cap: style.MonoFast, W: 64, H: 128}}
	GrayscaleSlow64x128Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128}}
	GrayscaleFast64x128Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128}}
	ColorSlow64x128Style     = def{id: style.ID{Cap: style.ColorSlow, W: 64, H: 128}}
	ColorFast64x128Style     = def{id: style.ID{Cap: style.ColorFast, W: 64, H: 128}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow64x128BatteryStyle      = subOf(MonoSlow64x128Style, source.SubBattery)
	MonoFast64x128BatteryStyle      = subOf(MonoFast64x128Style, source.SubBattery)
	GrayscaleSlow64x128BatteryStyle = subOf(GrayscaleSlow64x128Style, source.SubBattery)
	GrayscaleFast64x128BatteryStyle = subOf(GrayscaleFast64x128Style, source.SubBattery)
	ColorSlow64x128BatteryStyle     = subOf(ColorSlow64x128Style, source.SubBattery)
	ColorFast64x128BatteryStyle     = subOf(ColorFast64x128Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow64x128RailsStyle      = subOf(MonoSlow64x128Style, source.SubRails)
	MonoFast64x128RailsStyle      = subOf(MonoFast64x128Style, source.SubRails)
	GrayscaleSlow64x128RailsStyle = subOf(GrayscaleSlow64x128Style, source.SubRails)
	GrayscaleFast64x128RailsStyle = subOf(GrayscaleFast64x128Style, source.SubRails)
	ColorSlow64x128RailsStyle     = subOf(ColorSlow64x128Style, source.SubRails)
	ColorFast64x128RailsStyle     = subOf(ColorFast64x128Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow64x128EventsStyle      = subOf(MonoSlow64x128Style, source.SubEvents)
	MonoFast64x128EventsStyle      = subOf(MonoFast64x128Style, source.SubEvents)
	GrayscaleSlow64x128EventsStyle = subOf(GrayscaleSlow64x128Style, source.SubEvents)
	GrayscaleFast64x128EventsStyle = subOf(GrayscaleFast64x128Style, source.SubEvents)
	ColorSlow64x128EventsStyle     = subOf(ColorSlow64x128Style, source.SubEvents)
	ColorFast64x128EventsStyle     = subOf(ColorFast64x128Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow64x128USBStyle      = subOf(MonoSlow64x128Style, source.SubUSB)
	MonoFast64x128USBStyle      = subOf(MonoFast64x128Style, source.SubUSB)
	GrayscaleSlow64x128USBStyle = subOf(GrayscaleSlow64x128Style, source.SubUSB)
	GrayscaleFast64x128USBStyle = subOf(GrayscaleFast64x128Style, source.SubUSB)
	ColorSlow64x128USBStyle     = subOf(ColorSlow64x128Style, source.SubUSB)
	ColorFast64x128USBStyle     = subOf(ColorFast64x128Style, source.SubUSB)
)
