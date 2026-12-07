package source

import (
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// SampleInterval is how often the background sampler takes a utilization
// reading. Each reading covers the time since the previous one, so this is
// also the averaging window of every value shown.
const SampleInterval = time.Second

// Sampler takes a per-core utilization reading against the previous counter
// state and returns the new state. host.CPUUtilization is the production
// sampler; tests swap in a scripted one.
type Sampler func(prev host.CPUState) ([]float64, host.CPUState)

// sampler owns the cpu mode's sampling lifecycle: a background loop that reads
// utilization every SampleInterval, independent of the render rate, and the
// latest result rendering reads.
var sampler = struct {
	sync.Mutex
	fn     Sampler
	state  host.CPUState
	latest []float64
	stop   chan struct{}
}{fn: host.CPUUtilization}

// Activate starts the background sampling loop. It takes the first reading
// synchronously, which primes the counter state (utilization needs two
// readings, so values appear one interval later). Idempotent.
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

// sampleOnce takes one reading and stores it as the latest. The read itself
// runs outside the lock so rendering never waits on /proc.
func sampleOnce() {
	sampler.Lock()
	fn, prev := sampler.fn, sampler.state
	sampler.Unlock()

	latest, state := fn(prev)

	sampler.Lock()
	sampler.latest, sampler.state = latest, state
	sampler.Unlock()
}

// Latest returns the most recent reading: each core's busy fraction [0,1].
// Nil until two readings exist. The slice is never mutated after it is
// stored, so callers may read it freely.
func Latest() []float64 {
	sampler.Lock()
	defer sampler.Unlock()
	return sampler.latest
}

// Advance takes n readings now, as n sampling intervals would, so a scripted
// sampler can be stepped without a running loop (for tests).
func Advance(n int) {
	for i := 0; i < n; i++ {
		sampleOnce()
	}
}

// SetSampler replaces the sampler, clears carried state, and takes one reading
// immediately so the result is available without a running loop (for tests).
func SetSampler(fn Sampler) {
	sampler.Lock()
	sampler.fn = fn
	sampler.state = host.CPUState{}
	sampler.latest = nil
	sampler.Unlock()
	sampleOnce()
}
