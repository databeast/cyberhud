package source

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/style/color"
)

var AllowedShapes = []string{"auto", "linear", "ring", "arc", "pie"}
var AllowedLabelTiers = []string{"auto", "small", "normal", "large", "fullsize"}

func ValidShape(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	for _, allowed := range AllowedShapes {
		if allowed == s {
			return true
		}
	}
	return false
}

func ValidAccent(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "none" {
		return true
	}
	for _, allowed := range color.Names() {
		if allowed == s {
			return true
		}
	}
	return false
}

// Policy captures all runtime-configurable parameters for gauges mode.
type Policy struct {
	Shape      string
	ShowLabels bool
	LabelTier  string
	Accent     string

	DefaultMin float64
	DefaultMax float64

	Columns    int
	Rows       int
	TileGapPx  int
	PaddingPct int
}

// Settings is the policy as a gauges style uses it: the default shape and
// accent a gauge without its own falls back to, the label switch and tier,
// and the tile spacing.
type Settings struct {
	Shape      string
	ShowLabels bool
	LabelTier  string
	Accent     string
	TileGapPx  int
	PaddingPct int
}

// SettingsOf is p as the styles use it.
func SettingsOf(p Policy) Settings {
	return Settings{
		Shape: p.Shape, ShowLabels: p.ShowLabels, LabelTier: p.LabelTier,
		Accent: p.Accent, TileGapPx: p.TileGapPx, PaddingPct: p.PaddingPct,
	}
}

// View is what a gauges style places: the gauges and the settings.
type View struct {
	Gauges   GaugeSet
	Settings Settings
}

func DefaultPolicy() Policy {
	return Policy{
		Shape:      "auto",
		ShowLabels: true,
		LabelTier:  "normal",
		Accent:     "cyan",
		DefaultMin: 0,
		DefaultMax: 100,
		Columns:    0,
		Rows:       0,
		TileGapPx:  1,
		PaddingPct: 0,
	}
}

// clampedAtLeast0 is a whole number of at least 0 at the console; a stored
// value is clamped to 0..max.
func clampedAtLeast0(maxV int) policykit.Codec[int] {
	c := policykit.IntMin(0)
	c.Normalize = func(v, _ int) int { return min(max(v, 0), maxV) }
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("shape", policykit.Enum(AllowedShapes...), func(p *Policy) *string { return &p.Shape },
		"Default gauge shape when the payload does not override it."),
	policykit.Field("show_labels", policykit.Bool(), func(p *Policy) *bool { return &p.ShowLabels },
		"Render labels above each gauge tile."),
	policykit.Field("label_tier", policykit.Enum(AllowedLabelTiers...), func(p *Policy) *string { return &p.LabelTier },
		"Font tier used for gauge labels."),
	policykit.Field("accent", policykit.Enum(append(color.Names(), "none")...), func(p *Policy) *string { return &p.Accent },
		"Named accent color for gauge fills.", policykit.UsageHint("name|none")),
	policykit.Field("default_min", policykit.FloatAny(), func(p *Policy) *float64 { return &p.DefaultMin },
		"Default minimum value when a payload omits min."),
	policykit.Field("default_max", policykit.FloatAny(), func(p *Policy) *float64 { return &p.DefaultMax },
		"Default maximum value when a payload omits max."),
	policykit.Field("columns", policykit.IntMin(0), func(p *Policy) *int { return &p.Columns },
		"Explicit gauge grid columns, or 0 for auto.", policykit.UsageHint("int")),
	policykit.Field("rows", policykit.IntMin(0), func(p *Policy) *int { return &p.Rows },
		"Explicit gauge grid rows, or 0 for auto.", policykit.UsageHint("int")),
	policykit.Field("tile_gap_px", clampedAtLeast0(32), func(p *Policy) *int { return &p.TileGapPx },
		"Gap between gauge tiles in pixels.", policykit.UsageHint("int")),
	policykit.Field("padding_pct", clampedAtLeast0(25), func(p *Policy) *int { return &p.PaddingPct },
		"Layout inset percentage applied to the panel.", policykit.UsageHint("int")),
}

// RepairRange keeps the default range non-empty: a maximum at or below the
// minimum becomes the minimum plus one.
func RepairRange(p Policy) Policy {
	if p.DefaultMax <= p.DefaultMin {
		p.DefaultMax = p.DefaultMin + 1
	}
	return p
}
