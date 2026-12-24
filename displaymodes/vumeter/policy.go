package vumeter

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

type Policy = source.Policy

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "vumeter",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(vumeterRegistry.Substyles(), vumeterRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation: empty is segmented LEDs; bar or needle."),
	},
})

func init() {
	policy.Register("Query or set vumeter display options.")
}

// GetPolicy returns the current vumeter policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the vumeter policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

// DefaultPolicy returns the default vumeter policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }
