package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 212x104 panels.

var (
	MonoSlow212x104Style      = def{id: style.ID{Cap: style.MonoSlow, W: 212, H: 104}}
	MonoFast212x104Style      = def{id: style.ID{Cap: style.MonoFast, W: 212, H: 104}}
	GrayscaleSlow212x104Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104}}
	GrayscaleFast212x104Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104}}
	ColorSlow212x104Style     = def{id: style.ID{Cap: style.ColorSlow, W: 212, H: 104}}
	ColorFast212x104Style     = def{id: style.ID{Cap: style.ColorFast, W: 212, H: 104}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow212x104BatteryStyle      = subOf(MonoSlow212x104Style, source.SubBattery)
	MonoFast212x104BatteryStyle      = subOf(MonoFast212x104Style, source.SubBattery)
	GrayscaleSlow212x104BatteryStyle = subOf(GrayscaleSlow212x104Style, source.SubBattery)
	GrayscaleFast212x104BatteryStyle = subOf(GrayscaleFast212x104Style, source.SubBattery)
	ColorSlow212x104BatteryStyle     = subOf(ColorSlow212x104Style, source.SubBattery)
	ColorFast212x104BatteryStyle     = subOf(ColorFast212x104Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow212x104RailsStyle      = subOf(MonoSlow212x104Style, source.SubRails)
	MonoFast212x104RailsStyle      = subOf(MonoFast212x104Style, source.SubRails)
	GrayscaleSlow212x104RailsStyle = subOf(GrayscaleSlow212x104Style, source.SubRails)
	GrayscaleFast212x104RailsStyle = subOf(GrayscaleFast212x104Style, source.SubRails)
	ColorSlow212x104RailsStyle     = subOf(ColorSlow212x104Style, source.SubRails)
	ColorFast212x104RailsStyle     = subOf(ColorFast212x104Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow212x104EventsStyle      = subOf(MonoSlow212x104Style, source.SubEvents)
	MonoFast212x104EventsStyle      = subOf(MonoFast212x104Style, source.SubEvents)
	GrayscaleSlow212x104EventsStyle = subOf(GrayscaleSlow212x104Style, source.SubEvents)
	GrayscaleFast212x104EventsStyle = subOf(GrayscaleFast212x104Style, source.SubEvents)
	ColorSlow212x104EventsStyle     = subOf(ColorSlow212x104Style, source.SubEvents)
	ColorFast212x104EventsStyle     = subOf(ColorFast212x104Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow212x104USBStyle      = subOf(MonoSlow212x104Style, source.SubUSB)
	MonoFast212x104USBStyle      = subOf(MonoFast212x104Style, source.SubUSB)
	GrayscaleSlow212x104USBStyle = subOf(GrayscaleSlow212x104Style, source.SubUSB)
	GrayscaleFast212x104USBStyle = subOf(GrayscaleFast212x104Style, source.SubUSB)
	ColorSlow212x104USBStyle     = subOf(ColorSlow212x104Style, source.SubUSB)
	ColorFast212x104USBStyle     = subOf(ColorFast212x104Style, source.SubUSB)
)
