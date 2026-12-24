package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 480x320 panels.

var (
	MonoSlow480x320Style      = def{id: style.ID{Cap: style.MonoSlow, W: 480, H: 320}}
	MonoFast480x320Style      = def{id: style.ID{Cap: style.MonoFast, W: 480, H: 320}}
	GrayscaleSlow480x320Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320}}
	GrayscaleFast480x320Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320}}
	ColorSlow480x320Style     = def{id: style.ID{Cap: style.ColorSlow, W: 480, H: 320}}
	ColorFast480x320Style     = def{id: style.ID{Cap: style.ColorFast, W: 480, H: 320}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow480x320BatteryStyle      = subOf(MonoSlow480x320Style, source.SubBattery)
	MonoFast480x320BatteryStyle      = subOf(MonoFast480x320Style, source.SubBattery)
	GrayscaleSlow480x320BatteryStyle = subOf(GrayscaleSlow480x320Style, source.SubBattery)
	GrayscaleFast480x320BatteryStyle = subOf(GrayscaleFast480x320Style, source.SubBattery)
	ColorSlow480x320BatteryStyle     = subOf(ColorSlow480x320Style, source.SubBattery)
	ColorFast480x320BatteryStyle     = subOf(ColorFast480x320Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow480x320RailsStyle      = subOf(MonoSlow480x320Style, source.SubRails)
	MonoFast480x320RailsStyle      = subOf(MonoFast480x320Style, source.SubRails)
	GrayscaleSlow480x320RailsStyle = subOf(GrayscaleSlow480x320Style, source.SubRails)
	GrayscaleFast480x320RailsStyle = subOf(GrayscaleFast480x320Style, source.SubRails)
	ColorSlow480x320RailsStyle     = subOf(ColorSlow480x320Style, source.SubRails)
	ColorFast480x320RailsStyle     = subOf(ColorFast480x320Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow480x320EventsStyle      = subOf(MonoSlow480x320Style, source.SubEvents)
	MonoFast480x320EventsStyle      = subOf(MonoFast480x320Style, source.SubEvents)
	GrayscaleSlow480x320EventsStyle = subOf(GrayscaleSlow480x320Style, source.SubEvents)
	GrayscaleFast480x320EventsStyle = subOf(GrayscaleFast480x320Style, source.SubEvents)
	ColorSlow480x320EventsStyle     = subOf(ColorSlow480x320Style, source.SubEvents)
	ColorFast480x320EventsStyle     = subOf(ColorFast480x320Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow480x320USBStyle      = subOf(MonoSlow480x320Style, source.SubUSB)
	MonoFast480x320USBStyle      = subOf(MonoFast480x320Style, source.SubUSB)
	GrayscaleSlow480x320USBStyle = subOf(GrayscaleSlow480x320Style, source.SubUSB)
	GrayscaleFast480x320USBStyle = subOf(GrayscaleFast480x320Style, source.SubUSB)
	ColorSlow480x320USBStyle     = subOf(ColorSlow480x320Style, source.SubUSB)
	ColorFast480x320USBStyle     = subOf(ColorFast480x320Style, source.SubUSB)
)
