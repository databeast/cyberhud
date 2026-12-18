package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy captures all runtime-configurable parameters for the load mode.
type Policy struct {
	Font string // "auto" or a specific font ID
}

// DefaultPolicy returns the default load policy.
func DefaultPolicy() Policy {
	return Policy{Font: "auto"}
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
}
