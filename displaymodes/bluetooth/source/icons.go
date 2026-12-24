package source

import (
	"strings"

	font "github.com/databeast/cyberhud/display/surface/fonts"
)

// IconFor is the Material Icons glyph of e's row: the device's kind, from
// the icon name BlueZ gives it, or the Bluetooth glyph for the power row and
// for a device of unknown kind.
func IconFor(e Entry) rune {
	if e.Kind != KindDevice {
		return font.IconBluetooth
	}
	return deviceIcon(e.Icon)
}

// deviceIcon maps a BlueZ device icon name (freedesktop icon naming, such as
// "input-keyboard" or "audio-headset") to a Material Icons glyph.
func deviceIcon(name string) rune {
	switch {
	case name == "input-keyboard":
		return font.IconKeyboard
	case name == "input-mouse" || name == "input-tablet":
		return font.IconMouse
	case name == "input-gaming":
		return font.IconSportsEsports
	case name == "audio-headset" || name == "audio-headphones":
		return font.IconHeadphones
	case name == "audio-card" || strings.HasPrefix(name, "audio-"):
		return font.IconSpeaker
	case name == "phone":
		return font.IconSmartphone
	case name == "computer":
		return font.IconComputer
	case name == "printer":
		return font.IconPrint
	case name == "camera-photo" || name == "camera-video" || name == "camera-web":
		return font.IconVideocam
	case name == "video-display":
		return font.IconTv
	}
	return font.IconBluetooth
}
