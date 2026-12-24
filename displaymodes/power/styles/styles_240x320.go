package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 240x320 panels.

var (
	MonoSlow240x320Style      = def{id: style.ID{Cap: style.MonoSlow, W: 240, H: 320}}
	MonoFast240x320Style      = def{id: style.ID{Cap: style.MonoFast, W: 240, H: 320}}
	GrayscaleSlow240x320Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320}}
	GrayscaleFast240x320Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320}}
	ColorSlow240x320Style     = def{id: style.ID{Cap: style.ColorSlow, W: 240, H: 320}}
	ColorFast240x320Style     = def{id: style.ID{Cap: style.ColorFast, W: 240, H: 320}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow240x320BatteryStyle      = subOf(MonoSlow240x320Style, source.SubBattery)
	MonoFast240x320BatteryStyle      = subOf(MonoFast240x320Style, source.SubBattery)
	GrayscaleSlow240x320BatteryStyle = subOf(GrayscaleSlow240x320Style, source.SubBattery)
	GrayscaleFast240x320BatteryStyle = subOf(GrayscaleFast240x320Style, source.SubBattery)
	ColorSlow240x320BatteryStyle     = subOf(ColorSlow240x320Style, source.SubBattery)
	ColorFast240x320BatteryStyle     = subOf(ColorFast240x320Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow240x320RailsStyle      = subOf(MonoSlow240x320Style, source.SubRails)
	MonoFast240x320RailsStyle      = subOf(MonoFast240x320Style, source.SubRails)
	GrayscaleSlow240x320RailsStyle = subOf(GrayscaleSlow240x320Style, source.SubRails)
	GrayscaleFast240x320RailsStyle = subOf(GrayscaleFast240x320Style, source.SubRails)
	ColorSlow240x320RailsStyle     = subOf(ColorSlow240x320Style, source.SubRails)
	ColorFast240x320RailsStyle     = subOf(ColorFast240x320Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow240x320EventsStyle      = subOf(MonoSlow240x320Style, source.SubEvents)
	MonoFast240x320EventsStyle      = subOf(MonoFast240x320Style, source.SubEvents)
	GrayscaleSlow240x320EventsStyle = subOf(GrayscaleSlow240x320Style, source.SubEvents)
	GrayscaleFast240x320EventsStyle = subOf(GrayscaleFast240x320Style, source.SubEvents)
	ColorSlow240x320EventsStyle     = subOf(ColorSlow240x320Style, source.SubEvents)
	ColorFast240x320EventsStyle     = subOf(ColorFast240x320Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow240x320USBStyle      = subOf(MonoSlow240x320Style, source.SubUSB)
	MonoFast240x320USBStyle      = subOf(MonoFast240x320Style, source.SubUSB)
	GrayscaleSlow240x320USBStyle = subOf(GrayscaleSlow240x320Style, source.SubUSB)
	GrayscaleFast240x320USBStyle = subOf(GrayscaleFast240x320Style, source.SubUSB)
	ColorSlow240x320USBStyle     = subOf(ColorSlow240x320Style, source.SubUSB)
	ColorFast240x320USBStyle     = subOf(ColorFast240x320Style, source.SubUSB)
)
