package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures the runtime-configurable parameters of the fireplace mode.
type Policy struct {
	Speed     float64 // [0.1, 10.0], default 1.0: flame speed multiplier
	Intensity float64 // [0.1, 1.0], default 0.8: flame height and heat
	Cycle     float64 // [10, 600], default 90: seconds for one build, roar and die-back cycle
}

// DefaultPolicy returns the default fireplace policy.
func DefaultPolicy() Policy {
	return Policy{Speed: 1.0, Intensity: 0.8, Cycle: 90}
}

// Keys are the fireplace policy's console keys. Stored values are clamped to
// each key's range.
var Keys = []policykit.Key[Policy]{
	policykit.Field("speed", policykit.Float(0.1, 10.0), func(p *Policy) *float64 { return &p.Speed },
		"Flame speed multiplier.", policykit.DefaultText("1.0"), policykit.UsageHint("0.1-10.0")),
	policykit.Field("intensity", policykit.Float(0.1, 1.0), func(p *Policy) *float64 { return &p.Intensity },
		"Flame height and heat.", policykit.DefaultText("0.8"), policykit.UsageHint("0.1-1.0")),
	policykit.Field("cycle", policykit.Float(10, 600), func(p *Policy) *float64 { return &p.Cycle },
		"Seconds for one build, roar and die-back cycle.", policykit.DefaultText("90"), policykit.UsageHint("10-600")),
}
