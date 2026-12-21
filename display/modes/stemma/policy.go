package stemma

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
)

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "stemma",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[source.Policy]{
		policykit.Field("substyle", policykit.Substyle(stemmaRegistry.Substyles(), stemmaRegistry.NormalizeSubstyle),
			func(p *source.Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	},
})

func init() {
	policy.Register("Query or set STEMMA display options.")
}

// GetPolicy returns the current Stemma policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy updates the Stemma policy after normalization (thread-safe).
func SetPolicy(p source.Policy) { policy.Set(p) }

// DefaultPolicy returns the default Stemma policy.
func DefaultPolicy() source.Policy { return source.DefaultPolicy() }
