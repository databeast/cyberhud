package load

import (
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/load/source"
)

type Policy = source.Policy

// loadSnapshotter implements catalog.PolicySnapshotter for the load mode.
type loadSnapshotter struct{}

// SnapshotPolicy returns the current policy using wire-format keys.
func (loadSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

// RestorePolicy applies policy values from a wire-format map, normalizing
// them exactly as SetPolicy does.
func (loadSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := DefaultPolicy()
	if s, ok := data["style"].(string); ok {
		p.Style = s
	}
	if s, ok := data["font"].(string); ok {
		p.Font = s
	}
	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter("load", loadSnapshotter{})
}

// GetPolicy returns the current load policy (thread-safe).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy updates the load policy after normalization (thread-safe).
func SetPolicy(p Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

// DefaultPolicy returns the default load policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }

// normalizePolicy normalizes fields and drops a style the registry does not know.
func normalizePolicy(p Policy) Policy {
	p = source.NormalizePolicy(p)
	if p.Style != "" && loadRegistry.Lookup(p.Style) == nil {
		p.Style = ""
	}
	return p
}

// policyState holds the mutex-protected active policy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{policy: DefaultPolicy()}
