package source

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Policy controls ticker rendering and auto-scroll behavior. FontTier,
// LineMode, Direction and Accent stay strings: their values are shared with
// textlayout's constants and the feed's per-line directives.
type Policy struct {
	Font       string
	FontTier   string
	LineMode   string
	Direction  string
	AutoScroll time.Duration // between automatic advances; 0 is no auto-scroll
	Accent     string
	ShowGlow   bool
}

// DefaultPolicy returns the baseline behavior that matches existing ticker UX.
func DefaultPolicy() Policy {
	return Policy{
		Font:       "auto",
		FontTier:   "auto",
		LineMode:   textlayout.LineModeTruncate,
		Direction:  textlayout.TickerDirectionVertical,
		AutoScroll: 0,
		Accent:     "cyan",
		ShowGlow:   false,
	}
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
	policykit.Field("font_tier", policykit.Enum(AllowedFontTiers...), func(p *Policy) *string { return &p.FontTier },
		"Font size tier for panel-appropriate text rendering."),
	policykit.Field("line_mode", policykit.Enum(textlayout.LineModeTruncate, textlayout.LineModeClip), func(p *Policy) *string { return &p.LineMode },
		"How long lines are constrained to panel width."),
	policykit.Field("direction", policykit.Enum(textlayout.TickerDirectionVertical, "horizontal", textlayout.TickerDirectionNone), func(p *Policy) *string { return &p.Direction },
		"Ticker auto-scroll direction when supported by the panel."),
	policykit.Field("auto_scroll_ms", policykit.DurationMSAtLeast(0), func(p *Policy) *time.Duration { return &p.AutoScroll },
		"Milliseconds between automatic ticker advances."),
	policykit.Field("accent", policykit.Enum(append(color.Names(), "none")...), func(p *Policy) *string { return &p.Accent },
		"Named accent color from the shared palette.", policykit.UsageHint("name")),
	policykit.Field("show_glow", policykit.Bool(), func(p *Policy) *bool { return &p.ShowGlow },
		"Show accent-colored glow background (ColorFast panels only)."),
}
