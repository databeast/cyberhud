package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 320x480 panels.

var (
	MonoSlow320x480Style      = def{id: style.ID{Cap: style.MonoSlow, W: 320, H: 480}}
	MonoFast320x480Style      = def{id: style.ID{Cap: style.MonoFast, W: 320, H: 480}}
	GrayscaleSlow320x480Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480}}
	GrayscaleFast320x480Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480}}
	ColorSlow320x480Style     = def{id: style.ID{Cap: style.ColorSlow, W: 320, H: 480}}
	ColorFast320x480Style     = def{id: style.ID{Cap: style.ColorFast, W: 320, H: 480}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow320x480BatteryStyle      = subOf(MonoSlow320x480Style, source.SubBattery)
	MonoFast320x480BatteryStyle      = subOf(MonoFast320x480Style, source.SubBattery)
	GrayscaleSlow320x480BatteryStyle = subOf(GrayscaleSlow320x480Style, source.SubBattery)
	GrayscaleFast320x480BatteryStyle = subOf(GrayscaleFast320x480Style, source.SubBattery)
	ColorSlow320x480BatteryStyle     = subOf(ColorSlow320x480Style, source.SubBattery)
	ColorFast320x480BatteryStyle     = subOf(ColorFast320x480Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow320x480RailsStyle      = subOf(MonoSlow320x480Style, source.SubRails)
	MonoFast320x480RailsStyle      = subOf(MonoFast320x480Style, source.SubRails)
	GrayscaleSlow320x480RailsStyle = subOf(GrayscaleSlow320x480Style, source.SubRails)
	GrayscaleFast320x480RailsStyle = subOf(GrayscaleFast320x480Style, source.SubRails)
	ColorSlow320x480RailsStyle     = subOf(ColorSlow320x480Style, source.SubRails)
	ColorFast320x480RailsStyle     = subOf(ColorFast320x480Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow320x480EventsStyle      = subOf(MonoSlow320x480Style, source.SubEvents)
	MonoFast320x480EventsStyle      = subOf(MonoFast320x480Style, source.SubEvents)
	GrayscaleSlow320x480EventsStyle = subOf(GrayscaleSlow320x480Style, source.SubEvents)
	GrayscaleFast320x480EventsStyle = subOf(GrayscaleFast320x480Style, source.SubEvents)
	ColorSlow320x480EventsStyle     = subOf(ColorSlow320x480Style, source.SubEvents)
	ColorFast320x480EventsStyle     = subOf(ColorFast320x480Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow320x480USBStyle      = subOf(MonoSlow320x480Style, source.SubUSB)
	MonoFast320x480USBStyle      = subOf(MonoFast320x480Style, source.SubUSB)
	GrayscaleSlow320x480USBStyle = subOf(GrayscaleSlow320x480Style, source.SubUSB)
	GrayscaleFast320x480USBStyle = subOf(GrayscaleFast320x480Style, source.SubUSB)
	ColorSlow320x480USBStyle     = subOf(ColorSlow320x480Style, source.SubUSB)
	ColorFast320x480USBStyle     = subOf(ColorFast320x480Style, source.SubUSB)
)
