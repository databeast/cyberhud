package source

import (
	"image/color"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/runtime/host"
)

// Palette is the row colors for one class of panel.
type Palette struct {
	// Mono is a 1-bit panel, where the selected row's bar is lit and
	// everything on it must be drawn dark.
	Mono bool

	Connected color.RGBA // a connected device's lamp; a full battery
	Idle      color.RGBA // a paired device not connected
	Warn      color.RGBA // an action running; a low battery
	Alert     color.RGBA // a failed action; a critical battery
	Text      color.RGBA // labels, icons and messages
	Track     color.RGBA // the empty part of a battery bar
	Paper     color.RGBA // an unlit lamp's interior
}

var (
	white = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	black = color.RGBA{0x00, 0x00, 0x00, 0xFF}
	gray  = color.RGBA{0x96, 0x96, 0x96, 0xFF}
	track = color.RGBA{0x30, 0x30, 0x30, 0xFF}

	// ColorPalette is for panels that show color: the shared load ramp's
	// green, amber and red, so state reads as it does in every mode.
	ColorPalette = Palette{
		Connected: sharedcolor.LoadRamp(0),
		Idle:      gray,
		Warn:      sharedcolor.LoadRamp(0.5),
		Alert:     sharedcolor.LoadRamp(1),
		Text:      white,
		Track:     track,
		Paper:     black,
	}
	// GrayscalePalette is for panels with gray levels but no color: devices
	// not connected recede to gray, and the lamp's lit or unlit shape and the
	// bar's length carry the rest.
	GrayscalePalette = Palette{
		Connected: white, Idle: gray, Warn: white, Alert: white,
		Text: white, Track: track, Paper: black,
	}
	// MonoPalette is for 1-bit panels, where any gray could fall either side
	// of the on threshold: everything is white, and lit or unlit lamps carry
	// the state.
	MonoPalette = Palette{
		Mono:      true,
		Connected: white, Idle: white, Warn: white, Alert: white,
		Text: white, Track: black, Paper: black,
	}
)

// PaletteFor returns the row palette for a panel capability, given as
// textlayout.TextHints.Capability.
func PaletteFor(capability panelcap.Capability) Palette {
	switch {
	case capability >= panelcap.ColorSlow:
		return ColorPalette
	case capability >= panelcap.GrayscaleSlow:
		return GrayscalePalette
	default:
		return MonoPalette
	}
}

// onRow is the palette for one row: on a 1-bit panel the selected row sits
// on a lit bar, so its lamp, icon and battery are drawn dark on light.
func (p Palette) onRow(selected bool) Palette {
	if !p.Mono || !selected {
		return p
	}
	return Palette{
		Mono:      true,
		Connected: black, Idle: black, Warn: black, Alert: black,
		Text: black, Track: white, Paper: white,
	}
}

// TextFor is the color of e's label and icon.
func (p Palette) TextFor(e Entry) color.RGBA {
	switch e.State {
	case StateIdle:
		return p.Idle
	case StateFailed:
		return p.Alert
	}
	return p.Text
}

// LampFor is the color of e's lamp.
func (p Palette) LampFor(e Entry) color.RGBA {
	switch e.State {
	case StateConnected:
		return p.Connected
	case StateBusy:
		return p.Warn
	case StateFailed:
		return p.Alert
	}
	return p.Idle
}

// BatteryFor is the fill color of a battery bar at charge c.
func (p Palette) BatteryFor(c host.BatteryPercent) color.RGBA {
	switch {
	case c <= CriticalBattery:
		return p.Alert
	case c <= LowBattery:
		return p.Warn
	}
	return p.Connected
}
