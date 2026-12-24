package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 250x122 panels.

var (
	MonoSlow250x122Style      = def{id: style.ID{Cap: style.MonoSlow, W: 250, H: 122}}
	MonoFast250x122Style      = def{id: style.ID{Cap: style.MonoFast, W: 250, H: 122}}
	GrayscaleSlow250x122Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122}}
	GrayscaleFast250x122Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122}}
	ColorSlow250x122Style     = def{id: style.ID{Cap: style.ColorSlow, W: 250, H: 122}}
	ColorFast250x122Style     = def{id: style.ID{Cap: style.ColorFast, W: 250, H: 122}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow250x122BatteryStyle      = subOf(MonoSlow250x122Style, source.SubBattery)
	MonoFast250x122BatteryStyle      = subOf(MonoFast250x122Style, source.SubBattery)
	GrayscaleSlow250x122BatteryStyle = subOf(GrayscaleSlow250x122Style, source.SubBattery)
	GrayscaleFast250x122BatteryStyle = subOf(GrayscaleFast250x122Style, source.SubBattery)
	ColorSlow250x122BatteryStyle     = subOf(ColorSlow250x122Style, source.SubBattery)
	ColorFast250x122BatteryStyle     = subOf(ColorFast250x122Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow250x122RailsStyle      = subOf(MonoSlow250x122Style, source.SubRails)
	MonoFast250x122RailsStyle      = subOf(MonoFast250x122Style, source.SubRails)
	GrayscaleSlow250x122RailsStyle = subOf(GrayscaleSlow250x122Style, source.SubRails)
	GrayscaleFast250x122RailsStyle = subOf(GrayscaleFast250x122Style, source.SubRails)
	ColorSlow250x122RailsStyle     = subOf(ColorSlow250x122Style, source.SubRails)
	ColorFast250x122RailsStyle     = subOf(ColorFast250x122Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow250x122EventsStyle      = subOf(MonoSlow250x122Style, source.SubEvents)
	MonoFast250x122EventsStyle      = subOf(MonoFast250x122Style, source.SubEvents)
	GrayscaleSlow250x122EventsStyle = subOf(GrayscaleSlow250x122Style, source.SubEvents)
	GrayscaleFast250x122EventsStyle = subOf(GrayscaleFast250x122Style, source.SubEvents)
	ColorSlow250x122EventsStyle     = subOf(ColorSlow250x122Style, source.SubEvents)
	ColorFast250x122EventsStyle     = subOf(ColorFast250x122Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow250x122USBStyle      = subOf(MonoSlow250x122Style, source.SubUSB)
	MonoFast250x122USBStyle      = subOf(MonoFast250x122Style, source.SubUSB)
	GrayscaleSlow250x122USBStyle = subOf(GrayscaleSlow250x122Style, source.SubUSB)
	GrayscaleFast250x122USBStyle = subOf(GrayscaleFast250x122Style, source.SubUSB)
	ColorSlow250x122USBStyle     = subOf(ColorSlow250x122Style, source.SubUSB)
	ColorFast250x122USBStyle     = subOf(ColorFast250x122Style, source.SubUSB)
)
