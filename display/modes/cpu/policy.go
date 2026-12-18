package cpu

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/cpu/source"
)

type Policy = source.Policy

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "cpu",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(cpuRegistry.Substyles(), cpuRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
		policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
			"Font selection (auto or a registered font ID)."),
	},
})

func init() {
	policy.Register("Query or set cpu display options.")
}

// GetPolicy returns the current cpu policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the cpu policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

// DefaultPolicy returns the default cpu policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }
