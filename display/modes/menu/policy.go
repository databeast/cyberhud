package menu

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/menu/source"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "menu",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(menuRegistry.Substyles(), menuRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	},
})

func init() {
	policy.Register("Query or set menu display options.")
}

// GetPolicy returns the current menu policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy updates the menu policy after normalization (thread-safe).
func SetPolicy(p source.Policy) { policy.Set(p) }
