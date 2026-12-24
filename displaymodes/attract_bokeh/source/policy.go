package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the bokeh attract mode.
type Policy struct {
	Speed        float64 // [0.1, 10.0], default 1.0 — drift speed multiplier
	Density      float64 // [0.1, 1.0], default 0.5 — circle count scaling
	SizeVariance float64 // [0.0, 1.0], default 0.5 — radius spread (0=uniform, 1=max spread)
	Saturation   float64 // [0.0, 1.0], default 0.7 — color saturation
}

// Keys are the bokeh policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Drift speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("density", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Density },
		"Circle count scaling from 0.1 to 1.0.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("size_variance", policykit.Float(0.0, 1.0), func(p *Policy) *float64 { return &p.SizeVariance },
		"Radius spread, 0.0 uniform to 1.0 maximum.", policykit.UsageHint("0.0-1.0")),
	policykit.Field("saturation", policykit.Float(0.0, 1.0), func(p *Policy) *float64 { return &p.Saturation },
		"Color saturation from 0.0 to 1.0.", policykit.UsageHint("0.0-1.0")),
}

// DefaultPolicy returns the default bokeh policy with all fields initialized
// within their valid ranges.
func DefaultPolicy() Policy {
	return Policy{
		Speed:        1.0,
		Density:      0.5,
		SizeVariance: 0.5,
		Saturation:   0.7,
	}
}
