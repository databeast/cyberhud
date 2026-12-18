package gauges

import (
	"sync"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// state is the externally supplied gauge payload and a version that changes
// with it or with the policy, for the render cache key.
var state = struct {
	sync.RWMutex
	snap    source.GaugeSet
	version uint64
}{
	snap: source.GaugeSet{},
}

func sourceSnapshot() source.GaugeSet {
	state.RLock()
	defer state.RUnlock()
	return source.CloneGaugeSet(state.snap)
}

func sourceVersion() uint64 {
	state.RLock()
	defer state.RUnlock()
	return state.version
}

func bumpVersion() {
	state.Lock()
	state.version++
	state.Unlock()
}

func SetSnapshot(s source.GaugeSet) {
	state.Lock()
	defer state.Unlock()
	state.snap = source.CloneGaugeSet(s)
	state.version++
}
