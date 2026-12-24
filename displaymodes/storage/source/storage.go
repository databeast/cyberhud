package source

import (
	"log"
	"sort"
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// Sampler abstracts filesystem-usage collection, enabling mock implementations
// for testing without touching the real system.
type Sampler interface {
	// Sample returns the current usage of all monitored filesystems. The showAll
	// flag requests inclusion of pseudo/virtual filesystems (tmpfs, overlay, ...).
	// Rates are not part of it; the loop adds them.
	Sample(showAll bool) (StorageSnapshot, error)
	// ReadDisks returns the block devices' cumulative transfer counters.
	ReadDisks() host.DiskState
}

// NewSampler returns the production Sampler, which reads the host's mounted
// filesystems through runtime/host (empty on platforms host cannot read).
func NewSampler() Sampler { return newSampler() }

// sortMounts orders mounts most-used-first (descending Percent), breaking ties by
// mountpoint so ordering is deterministic. The root filesystem is always promoted
// to the front since it is the one operators care about most.
func sortMounts(mounts []MountUsage) {
	sort.SliceStable(mounts, func(i, j int) bool {
		if mounts[i].Mountpoint == "/" {
			return true
		}
		if mounts[j].Mountpoint == "/" {
			return false
		}
		pi, pj := mounts[i].Percent(), mounts[j].Percent()
		if pi != pj {
			return pi > pj
		}
		return mounts[i].Mountpoint < mounts[j].Mountpoint
	})
}

// ── Background sampling loop ────────────────────────────────────────────────

// loopState holds the lifecycle state for the background sampling goroutine.
var loopState struct {
	sync.Mutex
	stopCh chan struct{}
	// holders counts the activations not yet balanced by a Deactivate: one per
	// region showing the mode. The loop runs while it is above zero.
	holders int
}

// Activate starts the background sampling loop using the default platform
// sampler, or joins it when it is already running. Each Activate needs a
// matching Deactivate; the loop stops with the last one. refresh and showAll
// are re-read each tick so policy changes apply live.
func Activate(refresh func() time.Duration, showAll func() bool) {
	ActivateWith(NewSampler(), refresh, showAll)
}

// ActivateWith is Activate with the provided Sampler. A loop that is already
// running keeps its own sampler.
func ActivateWith(sampler Sampler, refresh func() time.Duration, showAll func() bool) {
	loopState.Lock()
	defer loopState.Unlock()

	loopState.holders++
	if loopState.stopCh != nil {
		return // already running
	}

	// Sample once synchronously so data is available on the activating tick.
	l := &loop{sampler: sampler, rates: newRateTracker()}
	l.sampleUsage(readShowAll(showAll))
	l.sampleRates()

	loopState.stopCh = make(chan struct{})
	go l.run(loopState.stopCh, refresh, showAll)
}

// Deactivate releases one activation and stops the background sampling loop
// with the last one. Deactivate with nothing active does nothing.
func Deactivate() {
	loopState.Lock()
	if loopState.holders > 0 {
		loopState.holders--
	}
	var ch chan struct{}
	if loopState.holders == 0 {
		ch = loopState.stopCh
		loopState.stopCh = nil
	}
	loopState.Unlock()

	if ch != nil {
		close(ch)
	}
}

// loop is one activation's sampling state. Usage (statfs on every mount) is
// read every refresh_ms; block-device counters every RateIntervalMS. Each read
// republishes the snapshot: the latest usage with the latest rates applied.
// Only the loop's goroutine touches it after activation.
type loop struct {
	sampler Sampler
	rates   *rateTracker
	usage   StorageSnapshot
}

func (l *loop) run(stopCh <-chan struct{}, refreshFunc func() time.Duration, showAllFunc func() bool) {
	refresh := readRefresh(refreshFunc)
	usageTick := time.NewTicker(refresh)
	defer usageTick.Stop()
	rateTick := time.NewTicker(RateIntervalMS * time.Millisecond)
	defer rateTick.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-rateTick.C:
			l.sampleRates()
		case <-usageTick.C:
			l.sampleUsage(readShowAll(showAllFunc))

			if next := readRefresh(refreshFunc); next != refresh {
				refresh = next
				usageTick.Reset(refresh)
			}
		}
	}
}

func (l *loop) sampleUsage(showAll bool) {
	snap, err := l.sampler.Sample(showAll)
	if err != nil {
		log.Printf("storage: Sample() error: %v", err)
		return
	}
	l.usage = snap
	UpdateSnapshot(l.rates.apply(l.usage))
}

func (l *loop) sampleRates() {
	l.rates.observe(l.sampler.ReadDisks())
	UpdateSnapshot(l.rates.apply(l.usage))
}

// readRefresh is the sampling interval: the policy's, which is normalized to
// MinRefresh..MaxRefresh, or DefaultRefresh without one.
func readRefresh(f func() time.Duration) time.Duration {
	if f == nil {
		return DefaultRefresh
	}
	return f()
}

func readShowAll(f func() bool) bool {
	if f == nil {
		return false
	}
	return f()
}

// ── Snapshot state ──────────────────────────────────────────────────────────

var snapshotState = struct {
	sync.RWMutex
	snap StorageSnapshot
}{}

// CurrentSnapshot returns the most recent storage snapshot (thread-safe).
func CurrentSnapshot() StorageSnapshot {
	snapshotState.RLock()
	defer snapshotState.RUnlock()
	return snapshotState.snap
}

// UpdateSnapshot stores a new storage snapshot (thread-safe).
func UpdateSnapshot(snap StorageSnapshot) {
	snapshotState.Lock()
	defer snapshotState.Unlock()
	snapshotState.snap = snap
}
