package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the popsquares mode.
//
// The defaults are deliberately calm: a modest grid, a low pop rate, and a cool
// palette, so out of the box the mode reads as a machine idling rather than a
// busy light show. Users can wind it up with the knobs if they want more.
type Policy struct {
	Speed     float64 // [0.1, 10.0], default 1.0 — overall animation rate (pop-and-fade cadence)
	GridScale float64 // [0.5, 4.0], default 1.0 — cell size multiplier (smaller = more, finer squares)
	PopRate   float64 // [0.1, 1.0], default 0.35 — fraction of cells gently active at once (kept low for the idle feel)
	Warmth    float64 // [0.0, 1.0], default 0.15 — palette temperature: 0 = cool blue/teal (idle), 1 = warm amber (busier)
}

// DefaultPolicy returns the default popsquares policy.
func DefaultPolicy() Policy {
	return Policy{
		Speed:     1.0,
		GridScale: 1.0,
		PopRate:   0.35,
		Warmth:    0.15,
	}
}

// Keys are the popsquares policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Animation rate: pop-and-fade cadence.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("grid_scale", policykit.Float(0.5, 4.0), func(p *Policy) *float64 { return &p.GridScale },
		"Cell size multiplier. Smaller values pack more, finer squares.", policykit.DefaultText("1.0"), policykit.UsageHint("0.5-4.0")),
	policykit.Field("pop_rate", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.PopRate },
		"Fraction of cells gently active at once. Low values read as idle.", policykit.UsageHint("0.1-1.0")),
	policykit.Field("warmth", policykit.Float(0.0, 1.0), func(p *Policy) *float64 { return &p.Warmth },
		"Palette temperature: 0 cool/idle (blue-teal), 1 warm/busy (amber).", policykit.UsageHint("0.0-1.0")),
}
