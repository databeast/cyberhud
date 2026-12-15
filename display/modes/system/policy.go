package system

import (
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/system/source"
)

type Policy = source.Policy

// systemSnapshotter implements catalog.PolicySnapshotter for the system mode.
type systemSnapshotter struct{}

// SnapshotPolicy returns the current system policy as a JSON-serializable map
// using snake_case keys matching the protocol wire format.
func (systemSnapshotter) SnapshotPolicy() map[string]interface{} {
	return GetPolicy().ToMap()
}

// RestorePolicy applies policy values from a JSON map, running them through
// the same normalization as SetPolicy. Keys use the protocol wire format.
func (systemSnapshotter) RestorePolicy(data map[string]interface{}) error {
	p := DefaultPolicy()

	if v, ok := data["substyle"]; ok {
		if s, ok := v.(string); ok {
			p.Substyle = s
		}
	}
	if v, ok := data["font"]; ok {
		if s, ok := v.(string); ok {
			p.Font = s
		}
	}

	SetPolicy(p)
	return nil
}

func init() {
	catalog.RegisterSnapshotter("system", systemSnapshotter{})
}

// GetPolicy returns the current system policy (thread-safe).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy updates the system policy after normalization (thread-safe).
func SetPolicy(p Policy) {
	policyState.Lock()
	defer policyState.Unlock()
	policyState.policy = normalizePolicy(p)
}

func DefaultPolicy() Policy {
	return source.DefaultPolicy()
}

// normalizePolicy ensures policy fields contain valid values and drops a
// sub-style the registry does not know.
func normalizePolicy(p Policy) Policy {
	p = source.NormalizePolicy(p)
	p.Substyle = systemRegistry.NormalizeSubstyle(p.Substyle)
	return p
}

// policyState holds the mutex-protected active policy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{
	policy: DefaultPolicy(),
}
