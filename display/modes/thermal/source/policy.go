package source

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// FGColor is the foreground palette: FGThermal colors by severity, the others
// are accents.
type FGColor string

const (
	FGThermal FGColor = "thermal"
	FGNone    FGColor = "none"
)

// FGColors is the fgcolor codec.
var FGColors = policykit.Enum[FGColor](FGThermal, "cyan", "green", "amber", "red", "white", FGNone)

// TempUnit is the temperature display unit.
type TempUnit string

const (
	Celsius    TempUnit = "C"
	Fahrenheit TempUnit = "F"
)

// TempUnits is the unit codec.
var TempUnits = policykit.Enum(Celsius, Fahrenheit)

// Sampling interval bounds.
const (
	MinRefresh     = 500 * time.Millisecond
	MaxRefresh     = 120 * time.Second
	DefaultRefresh = 2 * time.Second
)

// Policy captures all runtime-configurable parameters for the thermal mode.
// The border frame is configured by the framework's border_* keys, not here.
type Policy struct {
	Substyle       string        // "" (automatic) or one of the registry's sub-styles: "overview", "detail", ...
	Font           string        // "auto" or a registered font ID
	Refresh        time.Duration // sampling interval, MinRefresh..MaxRefresh
	WarnThreshold  int           // warning temperature in °C [0, ∞)
	CritThreshold  int           // critical temperature in °C [0, ∞), must be > WarnThreshold
	Unit           TempUnit
	FGColor        FGColor
	ShowLED        bool // LED activity indicator
	ShowRefreshBar bool // refresh progress bar
}

// DefaultPolicy returns the default thermal policy.
func DefaultPolicy() Policy {
	return Policy{
		Substyle:       "",
		Font:           "auto",
		Refresh:        DefaultRefresh,
		WarnThreshold:  70,
		CritThreshold:  90,
		Unit:           Celsius,
		FGColor:        FGThermal,
		ShowLED:        true,
		ShowRefreshBar: true,
	}
}

// refreshCodec is refresh_ms: whole milliseconds, MinRefresh..MaxRefresh; a
// stored zero or less is the default.
func refreshCodec() policykit.Codec[time.Duration] {
	c := policykit.DurationMS(MinRefresh, MaxRefresh)
	clamp := c.Normalize
	c.Normalize = func(d, def time.Duration) time.Duration {
		if d <= 0 {
			return def
		}
		return clamp(d, def)
	}
	return c
}

// SourceKeys are the keys after substyle, which the mode declares from its
// registry.
var SourceKeys = []policykit.Key[Policy]{
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
	policykit.Field("refresh_ms", refreshCodec(), func(p *Policy) *time.Duration { return &p.Refresh },
		"Sampling interval in milliseconds.", policykit.UsageHint("ms")),
	policykit.Field("warn_threshold", policykit.IntMin(0), func(p *Policy) *int { return &p.WarnThreshold },
		"Warning temperature threshold in °C.", policykit.UsageHint("°C")),
	policykit.Field("crit_threshold", policykit.IntMin(0), func(p *Policy) *int { return &p.CritThreshold },
		"Critical temperature threshold in °C.", policykit.UsageHint("°C")),
	policykit.Field("unit", TempUnits, func(p *Policy) *TempUnit { return &p.Unit }, "Temperature display unit."),
	policykit.Field("fgcolor", FGColors, func(p *Policy) *FGColor { return &p.FGColor }, "Foreground color palette."),
	policykit.Field("show_led", policykit.Bool(), func(p *Policy) *bool { return &p.ShowLED }, "Show LED activity indicator."),
	policykit.Field("show_refresh_bar", policykit.Bool(), func(p *Policy) *bool { return &p.ShowRefreshBar }, "Show refresh progress bar."),
}

// ValidateThresholds rejects a warning threshold at or above the critical one
// (requirement 2.6).
func ValidateThresholds(p Policy) string {
	if p.WarnThreshold >= p.CritThreshold {
		return fmt.Sprintf("warn_threshold (%d) must be < crit_threshold (%d)", p.WarnThreshold, p.CritThreshold)
	}
	return ""
}

// RepairThresholds restores the default thresholds when a stored pair breaks
// ValidateThresholds, since a stored policy cannot be rejected.
func RepairThresholds(p Policy) Policy {
	if ValidateThresholds(p) != "" {
		d := DefaultPolicy()
		p.WarnThreshold, p.CritThreshold = d.WarnThreshold, d.CritThreshold
	}
	return p
}
