package source

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// LabelTier is the font tier the labels are drawn in, as a ceiling: a label
// that does not fit at it is drawn smaller. The names are the font tiers',
// and TierAuto leaves the choice to the style.
type LabelTier string

const (
	TierAuto     LabelTier = "auto"
	TierSmall    LabelTier = "small"
	TierNormal   LabelTier = "normal"
	TierLarge    LabelTier = "large"
	TierHuge     LabelTier = "huge"
	TierColossal LabelTier = "colossal"
	TierFull     LabelTier = "full"
)

// LabelTiers is every label tier setting, in order.
var LabelTiers = []LabelTier{TierAuto, TierSmall, TierNormal, TierLarge, TierHuge, TierColossal, TierFull}

// Policy is the gauges mode's configuration. The gauges themselves are not
// part of it: they are pushed with the set and update commands.
type Policy struct {
	// Type is the type of a gauge whose payload names none.
	Type Type
	// ShowLabels draws each gauge's label; ShowValues its number.
	ShowLabels bool
	ShowValues bool
	LabelTier  LabelTier
	// Accent is the fill color of a gauge that names none.
	Accent sharedcolor.AccentName

	// DefaultMin and DefaultMax are the range of a gauge that names none.
	DefaultMin float64
	DefaultMax float64

	// Columns and Rows fix the grid the gauges fill, row by row; 0 leaves
	// that side to the layout.
	Columns int
	Rows    int

	TileGapPx  int
	PaddingPct int

	// StaleAfter is how long a gauge keeps its value on the panel without
	// being pushed again; 0 never marks one stale.
	StaleAfter time.Duration
}

// DefaultPolicy is the policy a fresh install starts with.
func DefaultPolicy() Policy {
	return Policy{
		Type:       Linear,
		ShowLabels: true,
		ShowValues: true,
		LabelTier:  TierAuto,
		Accent:     "green",
		DefaultMin: 0,
		DefaultMax: 100,
		TileGapPx:  1,
	}
}

// RepairRange keeps the default range non-empty: a maximum at or below the
// minimum becomes the minimum plus one.
func RepairRange(p Policy) Policy {
	if p.DefaultMax <= p.DefaultMin {
		p.DefaultMax = p.DefaultMin + 1
	}
	return p
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("type", policykit.Enum(Types...), func(p *Policy) *Type { return &p.Type },
		"Gauge type used when a gauge's payload names none."),
	policykit.Field("show_labels", policykit.Bool(), func(p *Policy) *bool { return &p.ShowLabels },
		"Draw each gauge's label."),
	policykit.Field("show_values", policykit.Bool(), func(p *Policy) *bool { return &p.ShowValues },
		"Draw each gauge's number, with its unit."),
	policykit.Field("label_tier", policykit.Enum(LabelTiers...), func(p *Policy) *LabelTier { return &p.LabelTier },
		"Largest font tier for labels; auto lets the style choose."),
	policykit.Field("accent", policykit.Enum(sharedcolor.StandardAccents...), func(p *Policy) *sharedcolor.AccentName { return &p.Accent },
		"Fill color of a gauge that names none."),
	policykit.Field("default_min", policykit.FloatAny(), func(p *Policy) *float64 { return &p.DefaultMin },
		"Range minimum of a gauge that names none."),
	policykit.Field("default_max", policykit.FloatAny(), func(p *Policy) *float64 { return &p.DefaultMax },
		"Range maximum of a gauge that names none."),
	policykit.Field("columns", policykit.Int(0, MaxGauges), func(p *Policy) *int { return &p.Columns },
		"Grid columns, or 0 to let the layout choose."),
	policykit.Field("rows", policykit.Int(0, MaxGauges), func(p *Policy) *int { return &p.Rows },
		"Grid rows, or 0 to let the layout choose."),
	policykit.Field("tile_gap_px", policykit.Int(0, 32), func(p *Policy) *int { return &p.TileGapPx },
		"Gap between gauge tiles in pixels."),
	policykit.Field("padding_pct", policykit.Int(0, 25), func(p *Policy) *int { return &p.PaddingPct },
		"Inset of the grid from the panel edges, as a percentage."),
	policykit.Field("stale_after_s", policykit.DurationSAtLeast(0), func(p *Policy) *time.Duration { return &p.StaleAfter },
		"Seconds a gauge may go without a push before it is marked stale; 0 never does.",
		policykit.UsageHint("seconds")),
}
