package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 800x480 panels.

var (
	MonoSlow800x480Style      = def{id: style.ID{Cap: style.MonoSlow, W: 800, H: 480}}
	MonoFast800x480Style      = def{id: style.ID{Cap: style.MonoFast, W: 800, H: 480}}
	GrayscaleSlow800x480Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480}}
	GrayscaleFast800x480Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480}}
	ColorSlow800x480Style     = def{id: style.ID{Cap: style.ColorSlow, W: 800, H: 480}}
	ColorFast800x480Style     = def{id: style.ID{Cap: style.ColorFast, W: 800, H: 480}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow800x480BatteryStyle      = subOf(MonoSlow800x480Style, source.SubBattery)
	MonoFast800x480BatteryStyle      = subOf(MonoFast800x480Style, source.SubBattery)
	GrayscaleSlow800x480BatteryStyle = subOf(GrayscaleSlow800x480Style, source.SubBattery)
	GrayscaleFast800x480BatteryStyle = subOf(GrayscaleFast800x480Style, source.SubBattery)
	ColorSlow800x480BatteryStyle     = subOf(ColorSlow800x480Style, source.SubBattery)
	ColorFast800x480BatteryStyle     = subOf(ColorFast800x480Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow800x480RailsStyle      = subOf(MonoSlow800x480Style, source.SubRails)
	MonoFast800x480RailsStyle      = subOf(MonoFast800x480Style, source.SubRails)
	GrayscaleSlow800x480RailsStyle = subOf(GrayscaleSlow800x480Style, source.SubRails)
	GrayscaleFast800x480RailsStyle = subOf(GrayscaleFast800x480Style, source.SubRails)
	ColorSlow800x480RailsStyle     = subOf(ColorSlow800x480Style, source.SubRails)
	ColorFast800x480RailsStyle     = subOf(ColorFast800x480Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow800x480EventsStyle      = subOf(MonoSlow800x480Style, source.SubEvents)
	MonoFast800x480EventsStyle      = subOf(MonoFast800x480Style, source.SubEvents)
	GrayscaleSlow800x480EventsStyle = subOf(GrayscaleSlow800x480Style, source.SubEvents)
	GrayscaleFast800x480EventsStyle = subOf(GrayscaleFast800x480Style, source.SubEvents)
	ColorSlow800x480EventsStyle     = subOf(ColorSlow800x480Style, source.SubEvents)
	ColorFast800x480EventsStyle     = subOf(ColorFast800x480Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow800x480USBStyle      = subOf(MonoSlow800x480Style, source.SubUSB)
	MonoFast800x480USBStyle      = subOf(MonoFast800x480Style, source.SubUSB)
	GrayscaleSlow800x480USBStyle = subOf(GrayscaleSlow800x480Style, source.SubUSB)
	GrayscaleFast800x480USBStyle = subOf(GrayscaleFast800x480Style, source.SubUSB)
	ColorSlow800x480USBStyle     = subOf(ColorSlow800x480Style, source.SubUSB)
	ColorFast800x480USBStyle     = subOf(ColorFast800x480Style, source.SubUSB)
)
