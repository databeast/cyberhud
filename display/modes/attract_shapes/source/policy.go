package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the shapes attract mode.
type Policy struct {
	Speed      float64 // rotation speed multiplier, [0.1, 10.0], default 1.0
	Density    float64 // visual density (unused for shapes, kept for uniformity), [0.1, 1.0], default 0.5
	ShapeCount int     // number of shapes to display, [1, 50], default 8
	PulseRate  float64 // scale oscillation rate in oscillations/second, [0.1, 5.0], default 1.0
	Complexity int     // number of polygon sides, [3, 8], default 6
}

// DefaultPolicy returns the default shapes policy with all fields initialized
// to valid values that do not trigger normalization.
func DefaultPolicy() Policy {
	return Policy{
		Speed:      1.0,
		Density:    0.5,
		ShapeCount: 8,
		PulseRate:  1.0,
		Complexity: 6,
	}
}

// Keys are the shapes policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Rotation speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Visual density (0.1 to 1.0).", policykit.UsageHint("0.1-1.0")),
	policykit.Field("shape_count", policykit.Int(1, 50), func(p *Policy) *int { return &p.ShapeCount },
		"Number of shapes to display."),
	policykit.Field("pulse_rate", policykit.Float(0.1, 5.0), func(p *Policy) *float64 { return &p.PulseRate },
		"Scale oscillation rate in oscillations/second.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-5.0")),
	policykit.Field("complexity", policykit.Int(3, 8), func(p *Policy) *int { return &p.Complexity },
		"Number of polygon sides (3-8)."),
}
