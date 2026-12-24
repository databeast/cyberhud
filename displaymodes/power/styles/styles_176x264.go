package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 176x264 panels.

var (
	MonoSlow176x264Style      = def{id: style.ID{Cap: style.MonoSlow, W: 176, H: 264}}
	MonoFast176x264Style      = def{id: style.ID{Cap: style.MonoFast, W: 176, H: 264}}
	GrayscaleSlow176x264Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264}}
	GrayscaleFast176x264Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264}}
	ColorSlow176x264Style     = def{id: style.ID{Cap: style.ColorSlow, W: 176, H: 264}}
	ColorFast176x264Style     = def{id: style.ID{Cap: style.ColorFast, W: 176, H: 264}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow176x264BatteryStyle      = subOf(MonoSlow176x264Style, source.SubBattery)
	MonoFast176x264BatteryStyle      = subOf(MonoFast176x264Style, source.SubBattery)
	GrayscaleSlow176x264BatteryStyle = subOf(GrayscaleSlow176x264Style, source.SubBattery)
	GrayscaleFast176x264BatteryStyle = subOf(GrayscaleFast176x264Style, source.SubBattery)
	ColorSlow176x264BatteryStyle     = subOf(ColorSlow176x264Style, source.SubBattery)
	ColorFast176x264BatteryStyle     = subOf(ColorFast176x264Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow176x264RailsStyle      = subOf(MonoSlow176x264Style, source.SubRails)
	MonoFast176x264RailsStyle      = subOf(MonoFast176x264Style, source.SubRails)
	GrayscaleSlow176x264RailsStyle = subOf(GrayscaleSlow176x264Style, source.SubRails)
	GrayscaleFast176x264RailsStyle = subOf(GrayscaleFast176x264Style, source.SubRails)
	ColorSlow176x264RailsStyle     = subOf(ColorSlow176x264Style, source.SubRails)
	ColorFast176x264RailsStyle     = subOf(ColorFast176x264Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow176x264EventsStyle      = subOf(MonoSlow176x264Style, source.SubEvents)
	MonoFast176x264EventsStyle      = subOf(MonoFast176x264Style, source.SubEvents)
	GrayscaleSlow176x264EventsStyle = subOf(GrayscaleSlow176x264Style, source.SubEvents)
	GrayscaleFast176x264EventsStyle = subOf(GrayscaleFast176x264Style, source.SubEvents)
	ColorSlow176x264EventsStyle     = subOf(ColorSlow176x264Style, source.SubEvents)
	ColorFast176x264EventsStyle     = subOf(ColorFast176x264Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow176x264USBStyle      = subOf(MonoSlow176x264Style, source.SubUSB)
	MonoFast176x264USBStyle      = subOf(MonoFast176x264Style, source.SubUSB)
	GrayscaleSlow176x264USBStyle = subOf(GrayscaleSlow176x264Style, source.SubUSB)
	GrayscaleFast176x264USBStyle = subOf(GrayscaleFast176x264Style, source.SubUSB)
	ColorSlow176x264USBStyle     = subOf(ColorSlow176x264Style, source.SubUSB)
	ColorFast176x264USBStyle     = subOf(ColorFast176x264Style, source.SubUSB)
)
