package source

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// TimeFormat is the clock's hour format.
type TimeFormat string

// DateFormat is the date row's layout; DateNone hides the row.
type DateFormat string

// SecondsBar is the style of the bar showing seconds within the minute.
type SecondsBar string

const (
	DateNone       DateFormat = "none"
	SecondsBarNone SecondsBar = "none"
)

// The policy's enum codecs.
var (
	TimeFormats = policykit.Enum[TimeFormat]("24h", "12h")
	DateFormats = policykit.Enum[DateFormat]("YYYY-MM-DD", "DD-MM-YYYY", "MM-DD-YYYY", DateNone)
	SecondsBars = policykit.Enum[SecondsBar](SecondsBarNone, "horizontal", "pie")
	FGColors    = policykit.Enum(sharedcolor.StandardAccents...)
)

// Policy captures all runtime-configurable parameters for the clock mode.
// The border frame is configured by the framework's border_* keys, not here.
type Policy struct {
	Substyle    string // "" (automatic) or one of the registry's sub-styles
	TimeFormat  TimeFormat
	DateFormat  DateFormat
	Timezone    string // IANA timezone string or "local"
	FGColor     sharedcolor.AccentName
	SecondsBar  SecondsBar
	ShowSeconds bool
	ShowWeekday bool
	BlinkColon  bool
	ShowLED     bool // LED seconds indicator
	ShowDaybar  bool // Sparkline day-progress bar
}

// DefaultPolicy returns the default clock policy.
func DefaultPolicy() Policy {
	return Policy{
		Substyle:    "",
		ShowSeconds: true,
		TimeFormat:  "24h",
		DateFormat:  "YYYY-MM-DD",
		Timezone:    "local",
		ShowWeekday: true,
		BlinkColon:  false,
		FGColor:     "cyan",
		ShowLED:     true,
		SecondsBar:  SecondsBarNone,
		ShowDaybar:  false,
	}
}

// timezoneCodec is timezone: "local" (any case) or an IANA identifier. A
// stored empty value is "local".
func timezoneCodec() policykit.Codec[string] {
	c := policykit.String(TimezoneValidator)
	c.Usage = "IANA|local"
	c.Normalize = func(v, _ string) string {
		v = strings.TrimSpace(v)
		if v == "" || strings.EqualFold(v, "local") {
			return "local"
		}
		return v
	}
	return c
}

// SourceKeys are the keys after substyle, which the mode declares from its
// registry.
var SourceKeys = []policykit.Key[Policy]{
	policykit.Field("show_seconds", policykit.Bool(), func(p *Policy) *bool { return &p.ShowSeconds },
		"Include seconds in the time string."),
	policykit.Field("time_format", TimeFormats, func(p *Policy) *TimeFormat { return &p.TimeFormat },
		"12-hour or 24-hour time display."),
	policykit.Field("date_format", DateFormats, func(p *Policy) *DateFormat { return &p.DateFormat },
		"Date layout or none to hide date row."),
	policykit.Field("timezone", timezoneCodec(), func(p *Policy) *string { return &p.Timezone },
		"IANA timezone identifier or local."),
	policykit.Field("show_weekday", policykit.Bool(), func(p *Policy) *bool { return &p.ShowWeekday },
		"Display the weekday name row."),
	policykit.Field("blink_colon", policykit.Bool(), func(p *Policy) *bool { return &p.BlinkColon },
		"Animate colon on/off each second."),
	policykit.Field("fgcolor", FGColors, func(p *Policy) *sharedcolor.AccentName { return &p.FGColor },
		"Foreground color for time text on color panels."),
	policykit.Field("show_led", policykit.Bool(), func(p *Policy) *bool { return &p.ShowLED },
		"Show LED seconds indicator when seconds digits hidden."),
	policykit.Field("seconds_bar", SecondsBars, func(p *Policy) *SecondsBar { return &p.SecondsBar },
		"Progress bar style showing seconds within current minute."),
	policykit.Field("show_daybar", policykit.Bool(), func(p *Policy) *bool { return &p.ShowDaybar },
		"Show sparkline bar indicating day progress."),
}
