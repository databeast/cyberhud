package source

import (
	"image/color"
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// SignalDisplay is how the signal strength is shown.
type SignalDisplay string

// SignalDisplays is the signal_display codec.
var SignalDisplays = policykit.Enum[SignalDisplay]("bars", "percentage", "dbm")

// FGColors is the fgcolor codec: the standard accents.
var FGColors = policykit.Enum(sharedcolor.StandardAccents...)

// Policy captures all runtime-configurable parameters for the WiFi mode.
type Policy struct {
	FGColor       sharedcolor.AccentName
	SignalDisplay SignalDisplay
	ShowFrequency bool
	ShowInterface bool
	ShowChannel   bool
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("fgcolor", FGColors, func(p *Policy) *sharedcolor.AccentName { return &p.FGColor },
		"Foreground color for WiFi display elements."),
	policykit.Field("signal_display", SignalDisplays, func(p *Policy) *SignalDisplay { return &p.SignalDisplay },
		"Signal strength display format."),
	policykit.Field("show_frequency", policykit.Bool(), func(p *Policy) *bool { return &p.ShowFrequency }, "Show WiFi frequency."),
	policykit.Field("show_interface", policykit.Bool(), func(p *Policy) *bool { return &p.ShowInterface }, "Show wireless interface name."),
	policykit.Field("show_channel", policykit.Bool(), func(p *Policy) *bool { return &p.ShowChannel }, "Show WiFi channel."),
}

func NormalizeText(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

// Settings is the policy as a WiFi style uses it: the accent color it
// resolves to and the display switches.
type Settings struct {
	Accent        color.RGBA
	SignalDisplay SignalDisplay
	ShowFrequency bool
	ShowInterface bool
	ShowChannel   bool
}

// SettingsOf resolves p for the styles.
func SettingsOf(p Policy) Settings {
	return Settings{
		Accent:        p.FGColor.RGBA(),
		SignalDisplay: p.SignalDisplay,
		ShowFrequency: p.ShowFrequency,
		ShowInterface: p.ShowInterface,
		ShowChannel:   p.ShowChannel,
	}
}

// View is what a WiFi style places: the reading and the settings.
type View struct {
	Data     WifiData
	Settings Settings
}
