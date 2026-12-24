package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the lake attract mode.
type Policy struct {
	Intensity float64 // [0.1, 1.0], default 0.5 — how hard it rains
}

// Keys are the lake policy's console keys. Stored values are clamped to each
// key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("intensity", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Intensity },
		"How hard it rains, from a few drops to a downpour.", policykit.UsageHint("0.1-1.0")),
}

// DefaultPolicy returns the default lake policy with all fields initialized
// within their valid ranges.
func DefaultPolicy() Policy {
	return Policy{Intensity: 0.5}
}
