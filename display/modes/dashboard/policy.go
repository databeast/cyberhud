package dashboard

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/dashboard/source"
)

// policy is the mode's live policy; source.Keys declares it.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:    "dashboard",
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
})

// SetPolicy updates the dashboard policy with normalization (thread-safe).
// An accent outside the allowed set becomes the default.
func SetPolicy(p source.Policy) { policy.Set(p) }

// GetPolicy returns a copy of the current policy (thread-safe).
func GetPolicy() source.Policy { return policy.Get() }

// ResetPolicy resets the dashboard policy to defaults. Used for testing.
func ResetPolicy() { policy.Set(source.DefaultPolicy()) }
