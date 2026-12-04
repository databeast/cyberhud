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
}

// Activate starts the background sampling loop using the default platform sampler.
// It is idempotent: calling Activate when the loop is already running is a no-op.
// refreshMS and showAll are re-read each tick so policy changes apply live.
func Activate(refreshMS func() int, showAll func() bool) {
	ActivateWith(NewSampler(), refreshMS, showAll)
}

// ActivateWith starts the background sampling loop using the provided Sampler.
// It is idempotent.
func ActivateWith(sampler Sampler, refreshMS func() int, showAll func() bool) {
	loopState.Lock()
	defer loopState.Unlock()

	if loopState.stopCh != nil {
		return // already running
	}

	// Sample once synchronously so data is available on the activating tick.
	l := &loop{sampler: sampler, rates: newRateTracker()}
	l.sampleUsage(readShowAll(showAll))
	l.sampleRates()

	loopState.stopCh = make(chan struct{})
	go l.run(loopState.stopCh, refreshMS, showAll)
}

// Deactivate stops the background sampling loop. It is idempotent.
func Deactivate() {
	loopState.Lock()
	ch := loopState.stopCh
	loopState.stopCh = nil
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

func (l *loop) run(stopCh <-chan struct{}, refreshMSFunc func() int, showAllFunc func() bool) {
	refreshMS := ClampRefreshMS(readRefresh(refreshMSFunc))
	usageTick := time.NewTicker(time.Duration(refreshMS) * time.Millisecond)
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

			newRefreshMS := ClampRefreshMS(readRefresh(refreshMSFunc))
			if newRefreshMS != refreshMS {
				refreshMS = newRefreshMS
				usageTick.Reset(time.Duration(refreshMS) * time.Millisecond)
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

func readRefresh(f func() int) int {
	if f == nil {
		return DefaultRefreshMS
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

// ResetSnapshotStateForTest clears the stored snapshot.
func ResetSnapshotStateForTest() { UpdateSnapshot(StorageSnapshot{}) }
