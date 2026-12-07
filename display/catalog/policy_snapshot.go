package catalog

import (
	"strings"
	"sync"
)

// PolicySnapshotter is implemented by mode packages that support policy persistence.
// ALL registered modes MUST implement this interface — use StubSnapshotter for
// modes without configurable parameters.
type PolicySnapshotter interface {
	// SnapshotPolicy returns the current policy as a JSON-serializable map.
	SnapshotPolicy() map[string]interface{}
	// RestorePolicy applies policy values from a JSON map (with normalization).
	RestorePolicy(data map[string]interface{}) error
}

// StubSnapshotter is a no-op implementation for modes without configurable params.
type StubSnapshotter struct{}

func (StubSnapshotter) SnapshotPolicy() map[string]interface{}     { return map[string]interface{}{} }
func (StubSnapshotter) RestorePolicy(map[string]interface{}) error { return nil }

var (
	snapshottersMu sync.RWMutex
	snapshotters   = map[string]PolicySnapshotter{}
)

// RegisterSnapshotter associates a mode ID with its PolicySnapshotter implementation.
func RegisterSnapshotter(modeID string, s PolicySnapshotter) {
	modeID = strings.ToLower(strings.TrimSpace(modeID))
	if modeID == "" || s == nil {
		return
	}
	snapshottersMu.Lock()
	defer snapshottersMu.Unlock()
	snapshotters[modeID] = s
}

// Snapshotter returns the PolicySnapshotter for a mode, or nil for an unknown
// mode. When policy extensions are registered, the result also snapshots and
// restores their values; a defined mode without a snapshotter of its own then
// gets one covering only the extensions.
func Snapshotter(modeID string) PolicySnapshotter {
	modeID = strings.ToLower(strings.TrimSpace(modeID))
	snapshottersMu.RLock()
	s := snapshotters[modeID]
	snapshottersMu.RUnlock()

	if len(policyExtensions()) == 0 {
		return s
	}
	if s == nil {
		if !isDefined(modeID) {
			return nil
		}
		s = StubSnapshotter{}
	}
	return extendedSnapshotter{modeID: modeID, inner: s}
}
