package cpu

import (
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/cpu/source"
)

type Policy = source.Policy

// cpuSnapshotter implements catalog.PolicySnapshotter for the cpu mode.
type cpuSnapshotter struct{}

// SnapshotPolicy returns the current policy using wire-format keys.
func (cpuSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

// RestorePolicy applies policy values from a wire-format map, normalizing
// them exactly as SetPolicy does.
func (cpuSnapshotter) RestorePolicy(data map[string]interface{}) error {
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
	catalog.RegisterSnapshotter("cpu", cpuSnapshotter{})
}

// GetPolicy returns the current cpu policy (thread-safe).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy updates the cpu policy after normalization (thread-safe).
func SetPolicy(p Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

// DefaultPolicy returns the default cpu policy.
func DefaultPolicy() Policy { return source.DefaultPolicy() }

// normalizePolicy normalizes fields and drops a style the registry does not know.
func normalizePolicy(p Policy) Policy {
	p = source.NormalizePolicy(p)
	if p.Style != "" && cpuRegistry.Lookup(p.Style) == nil {
		p.Style = ""
	}
	return p
}

// policyState holds the mutex-protected active policy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{policy: DefaultPolicy()}
