package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 480x800 panels.

var (
	MonoSlow480x800Style      = def{id: style.ID{Cap: style.MonoSlow, W: 480, H: 800}}
	MonoFast480x800Style      = def{id: style.ID{Cap: style.MonoFast, W: 480, H: 800}}
	GrayscaleSlow480x800Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800}}
	GrayscaleFast480x800Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800}}
	ColorSlow480x800Style     = def{id: style.ID{Cap: style.ColorSlow, W: 480, H: 800}}
	ColorFast480x800Style     = def{id: style.ID{Cap: style.ColorFast, W: 480, H: 800}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow480x800BatteryStyle      = subOf(MonoSlow480x800Style, source.SubBattery)
	MonoFast480x800BatteryStyle      = subOf(MonoFast480x800Style, source.SubBattery)
	GrayscaleSlow480x800BatteryStyle = subOf(GrayscaleSlow480x800Style, source.SubBattery)
	GrayscaleFast480x800BatteryStyle = subOf(GrayscaleFast480x800Style, source.SubBattery)
	ColorSlow480x800BatteryStyle     = subOf(ColorSlow480x800Style, source.SubBattery)
	ColorFast480x800BatteryStyle     = subOf(ColorFast480x800Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow480x800RailsStyle      = subOf(MonoSlow480x800Style, source.SubRails)
	MonoFast480x800RailsStyle      = subOf(MonoFast480x800Style, source.SubRails)
	GrayscaleSlow480x800RailsStyle = subOf(GrayscaleSlow480x800Style, source.SubRails)
	GrayscaleFast480x800RailsStyle = subOf(GrayscaleFast480x800Style, source.SubRails)
	ColorSlow480x800RailsStyle     = subOf(ColorSlow480x800Style, source.SubRails)
	ColorFast480x800RailsStyle     = subOf(ColorFast480x800Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow480x800EventsStyle      = subOf(MonoSlow480x800Style, source.SubEvents)
	MonoFast480x800EventsStyle      = subOf(MonoFast480x800Style, source.SubEvents)
	GrayscaleSlow480x800EventsStyle = subOf(GrayscaleSlow480x800Style, source.SubEvents)
	GrayscaleFast480x800EventsStyle = subOf(GrayscaleFast480x800Style, source.SubEvents)
	ColorSlow480x800EventsStyle     = subOf(ColorSlow480x800Style, source.SubEvents)
	ColorFast480x800EventsStyle     = subOf(ColorFast480x800Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow480x800USBStyle      = subOf(MonoSlow480x800Style, source.SubUSB)
	MonoFast480x800USBStyle      = subOf(MonoFast480x800Style, source.SubUSB)
	GrayscaleSlow480x800USBStyle = subOf(GrayscaleSlow480x800Style, source.SubUSB)
	GrayscaleFast480x800USBStyle = subOf(GrayscaleFast480x800Style, source.SubUSB)
	ColorSlow480x800USBStyle     = subOf(ColorSlow480x800Style, source.SubUSB)
	ColorFast480x800USBStyle     = subOf(ColorFast480x800Style, source.SubUSB)
)
