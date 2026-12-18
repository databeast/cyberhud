package cyberhudd

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
)

// PolicyStore holds all mode policies in memory. It is the single source of
// truth for current policy state. Updated whenever any mode's SetPolicy is called.
// Keyed by mode ID only — policy is global per mode, not per-region.
type PolicyStore struct {
	mu       sync.RWMutex
	policies map[string]json.RawMessage // modeID → policy JSON
}

// NewPolicyStore creates an initialized PolicyStore ready for use.
func NewPolicyStore() *PolicyStore {
	return &PolicyStore{
		policies: make(map[string]json.RawMessage),
	}
}

// Get returns the saved policy JSON for a mode, or nil if none.
func (ps *PolicyStore) Get(modeID string) json.RawMessage {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	return ps.policies[modeID]
}

// Set stores a policy snapshot for a mode.
func (ps *PolicyStore) Set(modeID string, data json.RawMessage) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.policies == nil {
		ps.policies = make(map[string]json.RawMessage)
	}
	ps.policies[modeID] = data
}

// All returns a copy of all stored policies (for serialization to disk).
func (ps *PolicyStore) All() map[string]json.RawMessage {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	cp := make(map[string]json.RawMessage, len(ps.policies))
	for k, v := range ps.policies {
		cp[k] = v
	}
	return cp
}

// RestoreInto applies the saved policy, if any, to a mode through its
// catalog snapshotter (which normalizes it). The daemon installs it as the
// region activation hook, so it runs before every activation, whatever the
// cause (Req 30).
func (ps *PolicyStore) RestoreInto(modeID string) {
	data := ps.Get(modeID)
	if data == nil {
		return
	}
	snap := catalog.Snapshotter(modeID)
	if snap == nil {
		return
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		log.Printf("policy restore: failed to parse saved policy for %q: %v", modeID, err)
		return
	}
	if err := snap.RestorePolicy(parsed); err != nil {
		log.Printf("policy restore: failed to apply saved policy for %q: %v", modeID, err)
	}
}

// Load adds saved policies, by mode ID, such as the config file's.
func (ps *PolicyStore) Load(policies map[string]json.RawMessage) {
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.policies == nil {
		ps.policies = make(map[string]json.RawMessage)
	}
	for modeID, data := range policies {
		ps.policies[modeID] = data
	}
}
