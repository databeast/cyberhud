package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 296x128 panels.

var (
	MonoSlow296x128Style      = def{id: style.ID{Cap: style.MonoSlow, W: 296, H: 128}}
	MonoFast296x128Style      = def{id: style.ID{Cap: style.MonoFast, W: 296, H: 128}}
	GrayscaleSlow296x128Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128}}
	GrayscaleFast296x128Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128}}
	ColorSlow296x128Style     = def{id: style.ID{Cap: style.ColorSlow, W: 296, H: 128}}
	ColorFast296x128Style     = def{id: style.ID{Cap: style.ColorFast, W: 296, H: 128}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow296x128BatteryStyle      = subOf(MonoSlow296x128Style, source.SubBattery)
	MonoFast296x128BatteryStyle      = subOf(MonoFast296x128Style, source.SubBattery)
	GrayscaleSlow296x128BatteryStyle = subOf(GrayscaleSlow296x128Style, source.SubBattery)
	GrayscaleFast296x128BatteryStyle = subOf(GrayscaleFast296x128Style, source.SubBattery)
	ColorSlow296x128BatteryStyle     = subOf(ColorSlow296x128Style, source.SubBattery)
	ColorFast296x128BatteryStyle     = subOf(ColorFast296x128Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow296x128RailsStyle      = subOf(MonoSlow296x128Style, source.SubRails)
	MonoFast296x128RailsStyle      = subOf(MonoFast296x128Style, source.SubRails)
	GrayscaleSlow296x128RailsStyle = subOf(GrayscaleSlow296x128Style, source.SubRails)
	GrayscaleFast296x128RailsStyle = subOf(GrayscaleFast296x128Style, source.SubRails)
	ColorSlow296x128RailsStyle     = subOf(ColorSlow296x128Style, source.SubRails)
	ColorFast296x128RailsStyle     = subOf(ColorFast296x128Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow296x128EventsStyle      = subOf(MonoSlow296x128Style, source.SubEvents)
	MonoFast296x128EventsStyle      = subOf(MonoFast296x128Style, source.SubEvents)
	GrayscaleSlow296x128EventsStyle = subOf(GrayscaleSlow296x128Style, source.SubEvents)
	GrayscaleFast296x128EventsStyle = subOf(GrayscaleFast296x128Style, source.SubEvents)
	ColorSlow296x128EventsStyle     = subOf(ColorSlow296x128Style, source.SubEvents)
	ColorFast296x128EventsStyle     = subOf(ColorFast296x128Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow296x128USBStyle      = subOf(MonoSlow296x128Style, source.SubUSB)
	MonoFast296x128USBStyle      = subOf(MonoFast296x128Style, source.SubUSB)
	GrayscaleSlow296x128USBStyle = subOf(GrayscaleSlow296x128Style, source.SubUSB)
	GrayscaleFast296x128USBStyle = subOf(GrayscaleFast296x128Style, source.SubUSB)
	ColorSlow296x128USBStyle     = subOf(ColorSlow296x128Style, source.SubUSB)
	ColorFast296x128USBStyle     = subOf(ColorFast296x128Style, source.SubUSB)
)
