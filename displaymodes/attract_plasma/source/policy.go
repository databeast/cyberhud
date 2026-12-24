package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the plasma mode.
type Policy struct {
	Speed     float64 // [0.1, 10.0], default 1.0 — morph speed multiplier
	Density   float64 // [0.1, 1.0], default 0.5 — unused, kept for uniformity
	CycleRate float64 // [0.1, 5.0], default 1.0 — color palette cycles/second
	BlobScale float64 // [0.5, 4.0], default 1.0 — spatial frequency multiplier
}

// DefaultPolicy returns the default plasma policy with all fields initialized.
func DefaultPolicy() Policy {
	return Policy{
		Speed:     1.0,
		Density:   0.5,
		CycleRate: 1.0,
		BlobScale: 1.0,
	}
}

// Keys are the plasma policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Morph speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Unused, kept for uniformity.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("cycle_rate", policykit.Float(0.1, 5.0), func(p *Policy) *float64 { return &p.CycleRate },
		"Color palette cycles per second.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-5.0")),
	policykit.Field("blob_scale", policykit.Float(0.5, 4.0), func(p *Policy) *float64 { return &p.BlobScale },
		"Spatial frequency multiplier for blob size.", policykit.DefaultText("1.0"), policykit.UsageHint("0.5-4.0")),
}
