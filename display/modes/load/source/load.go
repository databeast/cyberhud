package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// SampleInterval is how often the background sampler reads the process table.
// Each raw value covers the time since the previous reading.
const SampleInterval = time.Second

// Sampler reads per-process load against the previous reading and returns the
// new reading. host.ProcessLoad is the production sampler; tests swap in a
// scripted one.
type Sampler func(prev host.ProcessState) (host.ProcessSample, host.ProcessState)

// sampler owns the load mode's sampling lifecycle: a background loop that
// reads the process table every SampleInterval, independent of the render
// rate, and the latest snapshot rendering reads.
var sampler = struct {
	sync.Mutex
	fn      Sampler
	state   host.ProcessState
	strains strainTracker
	latest  Snapshot
	stop    chan struct{}
}{fn: host.ProcessLoad}

// Activate starts the background sampling loop. It takes the first reading
// synchronously, which primes the state (load needs two readings, so values
// appear one interval later). Idempotent.
func Activate() {
	sampler.Lock()
	if sampler.stop != nil {
		sampler.Unlock()
		return
	}
	stop := make(chan struct{})
	sampler.stop = stop
	sampler.Unlock()

	sampleOnce()
	go samplingLoop(stop)
}

// Deactivate stops the background sampling loop. Idempotent.
func Deactivate() {
	sampler.Lock()
	stop := sampler.stop
	sampler.stop = nil
	sampler.Unlock()
	if stop != nil {
		close(stop)
	}
}

// samplingLoop takes a reading every SampleInterval until stop is closed.
func samplingLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(SampleInterval)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			sampleOnce()
		}
	}
}

// sampleOnce takes one reading, folds it into the strain list (strain.go),
// and stores the result as the latest. The /proc read runs outside the lock
// so rendering never waits on it. A failed reading keeps the last snapshot.
func sampleOnce() {
	sampler.Lock()
	fn, prev := sampler.fn, sampler.state
	sampler.Unlock()

	sample, state := fn(prev)

	sampler.Lock()
	sampler.state = state
	if snap, ok := sampler.strains.update(sample); ok {
		sampler.latest = snap
	}
	sampler.Unlock()
}

// Latest returns the most recent snapshot: the things straining the system
// now, plus machine context. OK is false until two readings exist. The
// snapshot is never mutated after it is stored, so callers may read it freely.
func Latest() Snapshot {
	sampler.Lock()
	defer sampler.Unlock()
	return sampler.latest
}

// SetSampler replaces the sampler, clears carried state, and takes one reading
// immediately so a result is available without a running loop (for tests).
func SetSampler(fn Sampler) {
	sampler.Lock()
	sampler.fn = fn
	sampler.state = host.ProcessState{}
	sampler.strains = strainTracker{}
	sampler.latest = Snapshot{}
	sampler.Unlock()
	sampleOnce()
}

// Advance takes n readings back to back, as n sampling intervals would (for
// tests: lets sustained values settle without a running loop).
func Advance(n int) {
	for i := 0; i < n; i++ {
		sampleOnce()
	}
}
