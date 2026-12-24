package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the starfield mode.
type Policy struct {
	Speed   float64 // [0.1, 10.0], default 1.0 — travel speed multiplier
	Density float64 // [0.1, 1.0], default 0.5 — star density scaling
	Layers  int     // [1, 8], default 4 — depth layers
}

// DefaultPolicy returns the default starfield policy with all fields in valid range.
func DefaultPolicy() Policy {
	return Policy{
		Speed:   1.0,
		Density: 0.5,
		Layers:  4,
	}
}

// Keys are the starfield policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Travel speed multiplier (0.1-10.0).", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Star density scaling (0.1-1.0).", policykit.UsageHint("0.1-1.0")),
	policykit.Field("layers", policykit.Int(1, 8), func(p *Policy) *int { return &p.Layers },
		"Number of depth layers (1-8)."),
}
