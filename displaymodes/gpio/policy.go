package gpio

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/gpio/source"
)

// policy is the mode's live policy: source.Keys, and the substyle key, whose
// values come from the registry, which the source package cannot see.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "gpio",
	Default: source.DefaultPolicy,
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(gpioRegistry.Substyles(), gpioRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	}, source.Keys...),
})

// GetPolicy returns the current GPIO policy (thread-safe read).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the GPIO policy after normalization (thread-safe write).
// An fgcolor outside the allowed set is reset to the default.
func SetPolicy(p Policy) { policy.Set(p) }

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// AllowedFGColorValues returns a copy of the valid fgcolor values.
// Exported for use in property-based tests.
func AllowedFGColorValues() []string {
	return append([]string(nil), source.FGColors.Allowed...)
}
