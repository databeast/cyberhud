package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the particles mode.
type Policy struct {
	Speed   float64 // [0.1, 10.0], default 1.0 — particle speed multiplier
	Density float64 // [0.1, 1.0], default 0.5 — particle count scaling
	Drift   float64 // [0.0, 1.0], default 0.3 — random directional wander per frame
	Glow    float64 // [0.1, 1.0], default 0.5 — hue cycling intensity
}

// DefaultPolicy returns the default particles policy with all fields initialized.
func DefaultPolicy() Policy {
	return Policy{
		Speed:   1.0,
		Density: 0.5,
		Drift:   0.3,
		Glow:    0.5,
	}
}

// Keys are the particles policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Particle speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Particle count scaling factor from 0.1 to 1.0.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("drift", policykit.Float(0.0, 1.0), func(p *Policy) *float64 { return &p.Drift },
		"Random directional wander per frame, 0.0 to 1.0.", policykit.UsageHint("0.0-1.0")),
	policykit.Field("glow", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Glow },
		"Hue cycling intensity from 0.1 to 1.0.", policykit.UsageHint("0.1-1.0")),
}

// Fingerprint encodes every key of p, for change detection.
func Fingerprint(p Policy) string { return policykit.Fingerprint(Keys, p) }
