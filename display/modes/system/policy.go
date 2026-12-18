package system

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/system/source"
)

type Policy = source.Policy

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "system",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(systemRegistry.Substyles(), systemRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
		policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
			"Font selection (auto or a registered font ID)."),
	},
})

func init() {
	policy.Register("Query or set system display options.")
}

// GetPolicy returns the current system policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the system policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

func DefaultPolicy() Policy { return source.DefaultPolicy() }
