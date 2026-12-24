package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Power style declarations for 240x135 panels.

var (
	MonoSlow240x135Style      = def{id: style.ID{Cap: style.MonoSlow, W: 240, H: 135}}
	MonoFast240x135Style      = def{id: style.ID{Cap: style.MonoFast, W: 240, H: 135}}
	GrayscaleSlow240x135Style = def{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135}}
	GrayscaleFast240x135Style = def{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135}}
	ColorSlow240x135Style     = def{id: style.ID{Cap: style.ColorSlow, W: 240, H: 135}}
	ColorFast240x135Style     = def{id: style.ID{Cap: style.ColorFast, W: 240, H: 135}}
)

// The "battery" sub-style of each panel above: the cell's voltage, charge and trend.
var (
	MonoSlow240x135BatteryStyle      = subOf(MonoSlow240x135Style, source.SubBattery)
	MonoFast240x135BatteryStyle      = subOf(MonoFast240x135Style, source.SubBattery)
	GrayscaleSlow240x135BatteryStyle = subOf(GrayscaleSlow240x135Style, source.SubBattery)
	GrayscaleFast240x135BatteryStyle = subOf(GrayscaleFast240x135Style, source.SubBattery)
	ColorSlow240x135BatteryStyle     = subOf(ColorSlow240x135Style, source.SubBattery)
	ColorFast240x135BatteryStyle     = subOf(ColorFast240x135Style, source.SubBattery)
)

// The "rails" sub-style of each panel above: undervoltage and throttle flags.
var (
	MonoSlow240x135RailsStyle      = subOf(MonoSlow240x135Style, source.SubRails)
	MonoFast240x135RailsStyle      = subOf(MonoFast240x135Style, source.SubRails)
	GrayscaleSlow240x135RailsStyle = subOf(GrayscaleSlow240x135Style, source.SubRails)
	GrayscaleFast240x135RailsStyle = subOf(GrayscaleFast240x135Style, source.SubRails)
	ColorSlow240x135RailsStyle     = subOf(ColorSlow240x135Style, source.SubRails)
	ColorFast240x135RailsStyle     = subOf(ColorFast240x135Style, source.SubRails)
)

// The "events" sub-style of each panel above: the timeline of power events.
var (
	MonoSlow240x135EventsStyle      = subOf(MonoSlow240x135Style, source.SubEvents)
	MonoFast240x135EventsStyle      = subOf(MonoFast240x135Style, source.SubEvents)
	GrayscaleSlow240x135EventsStyle = subOf(GrayscaleSlow240x135Style, source.SubEvents)
	GrayscaleFast240x135EventsStyle = subOf(GrayscaleFast240x135Style, source.SubEvents)
	ColorSlow240x135EventsStyle     = subOf(ColorSlow240x135Style, source.SubEvents)
	ColorFast240x135EventsStyle     = subOf(ColorFast240x135Style, source.SubEvents)
)

// The "usb" sub-style of each panel above: the USB ports and devices that faulted.
var (
	MonoSlow240x135USBStyle      = subOf(MonoSlow240x135Style, source.SubUSB)
	MonoFast240x135USBStyle      = subOf(MonoFast240x135Style, source.SubUSB)
	GrayscaleSlow240x135USBStyle = subOf(GrayscaleSlow240x135Style, source.SubUSB)
	GrayscaleFast240x135USBStyle = subOf(GrayscaleFast240x135Style, source.SubUSB)
	ColorSlow240x135USBStyle     = subOf(ColorSlow240x135Style, source.SubUSB)
	ColorFast240x135USBStyle     = subOf(ColorFast240x135Style, source.SubUSB)
)
