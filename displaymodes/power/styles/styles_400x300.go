package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 400x300 panels.

var (
	MonoSlow400x300Style      = def{id: style.ID{Cap: style.MonoSlow, W: 400, H: 300}}
	MonoFast400x300Style      = def{id: style.ID{Cap: style.MonoFast, W: 400, H: 300}}
	GrayscaleSlow400x300Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300}}
	GrayscaleFast400x300Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300}}
	ColorSlow400x300Style     = def{id: style.ID{Cap: style.ColorSlow, W: 400, H: 300}}
	ColorFast400x300Style     = def{id: style.ID{Cap: style.ColorFast, W: 400, H: 300}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow400x300BatteryStyle      = subOf(MonoSlow400x300Style, source.SubBattery)
	MonoFast400x300BatteryStyle      = subOf(MonoFast400x300Style, source.SubBattery)
	GrayscaleSlow400x300BatteryStyle = subOf(GrayscaleSlow400x300Style, source.SubBattery)
	GrayscaleFast400x300BatteryStyle = subOf(GrayscaleFast400x300Style, source.SubBattery)
	ColorSlow400x300BatteryStyle     = subOf(ColorSlow400x300Style, source.SubBattery)
	ColorFast400x300BatteryStyle     = subOf(ColorFast400x300Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow400x300RailsStyle      = subOf(MonoSlow400x300Style, source.SubRails)
	MonoFast400x300RailsStyle      = subOf(MonoFast400x300Style, source.SubRails)
	GrayscaleSlow400x300RailsStyle = subOf(GrayscaleSlow400x300Style, source.SubRails)
	GrayscaleFast400x300RailsStyle = subOf(GrayscaleFast400x300Style, source.SubRails)
	ColorSlow400x300RailsStyle     = subOf(ColorSlow400x300Style, source.SubRails)
	ColorFast400x300RailsStyle     = subOf(ColorFast400x300Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow400x300EventsStyle      = subOf(MonoSlow400x300Style, source.SubEvents)
	MonoFast400x300EventsStyle      = subOf(MonoFast400x300Style, source.SubEvents)
	GrayscaleSlow400x300EventsStyle = subOf(GrayscaleSlow400x300Style, source.SubEvents)
	GrayscaleFast400x300EventsStyle = subOf(GrayscaleFast400x300Style, source.SubEvents)
	ColorSlow400x300EventsStyle     = subOf(ColorSlow400x300Style, source.SubEvents)
	ColorFast400x300EventsStyle     = subOf(ColorFast400x300Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow400x300USBStyle      = subOf(MonoSlow400x300Style, source.SubUSB)
	MonoFast400x300USBStyle      = subOf(MonoFast400x300Style, source.SubUSB)
	GrayscaleSlow400x300USBStyle = subOf(GrayscaleSlow400x300Style, source.SubUSB)
	GrayscaleFast400x300USBStyle = subOf(GrayscaleFast400x300Style, source.SubUSB)
	ColorSlow400x300USBStyle     = subOf(ColorSlow400x300Style, source.SubUSB)
	ColorFast400x300USBStyle     = subOf(ColorFast400x300Style, source.SubUSB)
)
