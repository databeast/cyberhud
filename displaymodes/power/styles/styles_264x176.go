package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 264x176 panels.

var (
	MonoSlow264x176Style      = def{id: style.ID{Cap: style.MonoSlow, W: 264, H: 176}}
	MonoFast264x176Style      = def{id: style.ID{Cap: style.MonoFast, W: 264, H: 176}}
	GrayscaleSlow264x176Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176}}
	GrayscaleFast264x176Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176}}
	ColorSlow264x176Style     = def{id: style.ID{Cap: style.ColorSlow, W: 264, H: 176}}
	ColorFast264x176Style     = def{id: style.ID{Cap: style.ColorFast, W: 264, H: 176}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow264x176BatteryStyle      = subOf(MonoSlow264x176Style, source.SubBattery)
	MonoFast264x176BatteryStyle      = subOf(MonoFast264x176Style, source.SubBattery)
	GrayscaleSlow264x176BatteryStyle = subOf(GrayscaleSlow264x176Style, source.SubBattery)
	GrayscaleFast264x176BatteryStyle = subOf(GrayscaleFast264x176Style, source.SubBattery)
	ColorSlow264x176BatteryStyle     = subOf(ColorSlow264x176Style, source.SubBattery)
	ColorFast264x176BatteryStyle     = subOf(ColorFast264x176Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow264x176RailsStyle      = subOf(MonoSlow264x176Style, source.SubRails)
	MonoFast264x176RailsStyle      = subOf(MonoFast264x176Style, source.SubRails)
	GrayscaleSlow264x176RailsStyle = subOf(GrayscaleSlow264x176Style, source.SubRails)
	GrayscaleFast264x176RailsStyle = subOf(GrayscaleFast264x176Style, source.SubRails)
	ColorSlow264x176RailsStyle     = subOf(ColorSlow264x176Style, source.SubRails)
	ColorFast264x176RailsStyle     = subOf(ColorFast264x176Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow264x176EventsStyle      = subOf(MonoSlow264x176Style, source.SubEvents)
	MonoFast264x176EventsStyle      = subOf(MonoFast264x176Style, source.SubEvents)
	GrayscaleSlow264x176EventsStyle = subOf(GrayscaleSlow264x176Style, source.SubEvents)
	GrayscaleFast264x176EventsStyle = subOf(GrayscaleFast264x176Style, source.SubEvents)
	ColorSlow264x176EventsStyle     = subOf(ColorSlow264x176Style, source.SubEvents)
	ColorFast264x176EventsStyle     = subOf(ColorFast264x176Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow264x176USBStyle      = subOf(MonoSlow264x176Style, source.SubUSB)
	MonoFast264x176USBStyle      = subOf(MonoFast264x176Style, source.SubUSB)
	GrayscaleSlow264x176USBStyle = subOf(GrayscaleSlow264x176Style, source.SubUSB)
	GrayscaleFast264x176USBStyle = subOf(GrayscaleFast264x176Style, source.SubUSB)
	ColorSlow264x176USBStyle     = subOf(ColorSlow264x176Style, source.SubUSB)
	ColorFast264x176USBStyle     = subOf(ColorFast264x176Style, source.SubUSB)
)
