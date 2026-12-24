package storage

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/storage/source"
)

type Policy = source.Policy
type StorageSnapshot = source.StorageSnapshot
type MountUsage = source.MountUsage
type DiskUsage = source.DiskUsage

// DefaultPolicy returns the default storage policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }

// legacyFocus is the focus view's name before there were two of them. A stored
// substyle of that name means what focus-activity does now.
const legacyFocus = "focus"

// normalizeSubstyle is the registry's NormalizeSubstyle that also maps the
// legacy "focus" onto "focus-activity", so a stored policy keeps its view.
func normalizeSubstyle(sub string) string {
	if strings.EqualFold(strings.TrimSpace(sub), legacyFocus) {
		return "focus-activity"
	}
	return storageRegistry.NormalizeSubstyle(sub)
}

// policy is the mode's live policy: the substyle, whose values come from the
// registry, then source.SourceKeys.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "storage",
	Default: source.DefaultPolicy,
	Keys: append([]policykit.Key[Policy]{
		policykit.Field("substyle", policykit.Substyle(storageRegistry.Substyles(), normalizeSubstyle),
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
