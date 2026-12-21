package storage

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/storage/source"
)

type Policy = source.Policy
type StorageSnapshot = source.StorageSnapshot
type MountUsage = source.MountUsage

// DefaultPolicy returns the default storage policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }

// policy is the mode's live policy: the substyle, whose values come from the
// registry, then source.SourceKeys.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "storage",
	Default: source.DefaultPolicy,
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(storageRegistry.Substyles(), storageRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	}, source.SourceKeys...),
})

func init() {
	policy.Register("Query or set storage display options.")
}

// GetPolicy returns the current storage policy (thread-safe).
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the storage policy after normalization (thread-safe).
func SetPolicy(p Policy) { policy.Set(p) }
