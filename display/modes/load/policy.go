package load

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/load/source"
)

type Policy = source.Policy

// policy is the mode's live policy; source.Keys declares it.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "load",
	Default: source.DefaultPolicy,
	Keys:    source.Keys,
})

func init() {
	policy.Register("Query or set load display options.")
}

// GetPolicy returns the current load policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the load policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }

// DefaultPolicy returns the default load policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }
