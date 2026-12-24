package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the geometric attract mode.
type Policy struct {
	Speed         float64 // [0.1, 10.0], default 1.0 — animation speed multiplier
	Density       float64 // [0.1, 1.0], default 0.5 — cluster count scaling
	GlowIntensity float64 // [0.0, 1.0], default 1.0 — glow effect strength
	FragmentRate  float64 // [0.0, 2.0], default 1.0 — pseudocode fragment spawn rate
}

// DefaultPolicy returns the default geometric policy with all fields initialized
// within their valid ranges.
func DefaultPolicy() Policy {
	return Policy{
		Speed:         1.0,
		Density:       0.5,
		GlowIntensity: 1.0,
		FragmentRate:  1.0,
	}
}

// Keys are the geometric policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Animation speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Cluster count scaling from 0.1 to 1.0.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("glow_intensity", policykit.Float(0.0, 1.0), func(p *Policy) *float64 { return &p.GlowIntensity },
		"Glow effect strength from 0.0 to 1.0.", policykit.DefaultText("1.0"), policykit.UsageHint("0.0-1.0")),
	policykit.Field("fragment_rate", policykit.Float(0.0, 2.0), func(p *Policy) *float64 { return &p.FragmentRate },
		"Pseudocode fragment spawn rate from 0.0 to 2.0.", policykit.DefaultText("1.0"), policykit.UsageHint("0.0-2.0")),
}
