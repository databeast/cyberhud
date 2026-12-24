package source

import (
	"log"
	"sync"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// TripPoint represents a kernel-defined temperature threshold for a thermal zone.
type TripPoint struct {
	Type  string  // e.g., "critical", "hot", "passive"
	TempC float64 // temperature in degrees Celsius
}

// ZoneReading represents a single thermal zone's current state.
type ZoneReading struct {
	ZoneID     int
	Label      string
	TempC      float64
	TripPoints []TripPoint
}

// zoneHistory is a ring buffer storing the last 64 temperature samples for a zone.
type zoneHistory struct {
	samples [64]float64
	head    int // next write position
	count   int // number of populated slots (0..64)
}

// ZoneHistory exposes the thermal history ring buffer for package-level tests.
type ZoneHistory = zoneHistory

// Append adds a temperature sample to the ring buffer.
func (h *zoneHistory) Append(temp float64) {
	h.samples[h.head] = temp
	h.head = (h.head + 1) % 64
	if h.count < 64 {
		h.count++
	}
}

// History returns 64 values oldest-first, zero-padded for unpopulated slots.
func (h *zoneHistory) History() []float64 {
	result := make([]float64, 64)
	if h.count == 0 {
		return result
	}
	// Start reading from the oldest entry
	start := (h.head - h.count + 64) % 64
	// Leading zeros for unpopulated slots
	offset := 64 - h.count
	for i := 0; i < h.count; i++ {
		idx := (start + i) % 64
		result[offset+i] = h.samples[idx]
	}
	return result
}

// historyState holds per-zone sliding window histories, keyed by zone ID.
var historyState = struct {
	sync.RWMutex
	zones map[int]*zoneHistory
}{
	zones: make(map[int]*zoneHistory),
}

// RecordHistory appends a temperature sample for the given zone ID.
// Called by the sampler/refresh loop after each successful sample.
func RecordHistory(zoneID int, tempC float64) {
	historyState.Lock()
	defer historyState.Unlock()
	h, ok := historyState.zones[zoneID]
	if !ok {
		h = &zoneHistory{}
		historyState.zones[zoneID] = h
	}
	h.Append(tempC)
}

// GetHistory returns the 64-sample history for a zone (oldest first, zero-padded).
func GetHistory(zoneID int) []float64 {
	historyState.RLock()
	defer historyState.RUnlock()
	h, ok := historyState.zones[zoneID]
	if !ok {
		return make([]float64, 64)
	}

	return h.History()
}

// loopState holds the lifecycle state for the background sampling goroutine.
var loopState struct {
	sync.Mutex
	stopCh  chan struct{}
	sampler Sampler
}

// Activate starts the background sampling loop using the default LinuxSampler.
// It is idempotent: calling Activate() when the loop is already running is a no-op.
func Activate(refresh func() time.Duration) {
	log.Printf("thermal: Activate() called")
	ActivateWith(NewLinuxSampler(), refresh)
}

// ActivateWith starts the background sampling loop using the provided Sampler.
// It is idempotent: calling ActivateWith() when the loop is already running is a no-op.
func ActivateWith(sampler Sampler, refresh func() time.Duration) {
	loopState.Lock()
	defer loopState.Unlock()

	// Already running: idempotent no-op.
	if loopState.stopCh != nil {
		log.Printf("thermal: ActivateWith() called but already running, skipping")
		return
	}

	log.Printf("thermal: starting sampling loop")

	// Perform the first sample synchronously so data is available immediately
	// on the same render tick that triggers activation.
	doSample(sampler)

	loopState.sampler = sampler
	loopState.stopCh = make(chan struct{})
	go samplingLoop(sampler, loopState.stopCh, refresh)
}

// Deactivate stops the background sampling loop.
// It is idempotent: calling Deactivate() when the loop is not running is a no-op.
func Deactivate() {
	loopState.Lock()
	ch := loopState.stopCh
	loopState.stopCh = nil
	loopState.sampler = nil
	loopState.Unlock()

	if ch != nil {
		close(ch)
	}
}

// SampleActive takes one sample with the running loop's sampler and stores it.
// It reports false when no loop is running or the sample has no zones.
func SampleActive() (ThermalSnapshot, bool) {
	loopState.Lock()
	sampler := loopState.sampler
	loopState.Unlock()
	if sampler == nil {
		return ThermalSnapshot{}, false
	}
	snap, err := sampler.Sample()
	if err != nil || len(snap.Zones) == 0 {
		return ThermalSnapshot{}, false
	}
	UpdateSnapshot(snap)
	for _, z := range snap.Zones {
		RecordHistory(z.ZoneID, z.TempC)
	}
	return snap, true
}

// samplingLoop is the background goroutine that periodically samples thermal data.
// It exits when stopCh is closed. On each tick it calls sampler.Sample(), and on
// success updates the snapshot and records history for each zone.
// It calls refreshFunc after each sample to pick up refresh interval changes
// without restarting the loop.
func samplingLoop(sampler Sampler, stopCh <-chan struct{}, refreshFunc func() time.Duration) {
	refresh := readRefresh(refreshFunc)
	ticker := time.NewTicker(refresh)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			doSample(sampler)

			// Re-read policy to pick up refresh changes without restarting the loop.
			if next := readRefresh(refreshFunc); next != refresh {
				refresh = next
				ticker.Reset(refresh)
			}

		}
	}
}

// readRefresh is the sampling interval: the policy's, which is normalized to
// MinRefresh..MaxRefresh, or DefaultRefresh without one.
func readRefresh(f func() time.Duration) time.Duration {
	if f == nil {
		return DefaultRefresh
	}
	return f()
}

// doSample calls the sampler and, on success, updates the snapshot state and records
// history for each zone. On error it does nothing (preserving existing snapshot state).
func doSample(sampler Sampler) {
	snap, err := sampler.Sample()
	if err != nil {
		log.Printf("thermal: Sample() error: %v", err)
		return
	}
	UpdateSnapshot(snap)
	for _, z := range snap.Zones {
		RecordHistory(z.ZoneID, z.TempC)
	}
}

// snapshotState holds the latest sampled thermal snapshot, protected by a mutex.
var snapshotState = struct {
	sync.RWMutex
	snap ThermalSnapshot
}{}

// CurrentSnapshot returns the most recent thermal snapshot (thread-safe).
// If no sample has been taken yet, returns an empty ThermalSnapshot.
func CurrentSnapshot() ThermalSnapshot {
	snapshotState.RLock()
	defer snapshotState.RUnlock()
	return snapshotState.snap
}

// UpdateSnapshot stores a new thermal snapshot (thread-safe).
// Called by the refresh loop when a new sample is collected.
func UpdateSnapshot(snap ThermalSnapshot) {
	snapshotState.Lock()
	defer snapshotState.Unlock()
	snapshotState.snap = snap
}

// Sampler abstracts thermal data collection, enabling mock implementations
// for testing without the host's thermal zones.
type Sampler interface {
	Sample() (ThermalSnapshot, error)
}

// LinuxSampler implements Sampler from the host's thermal zones
// (host.ThermalZones) and fans.
type LinuxSampler struct {
	zones func() ([]host.ThermalZone, error)
	fans  func() []host.Fan // fan reader; nil reads no fans
}

// NewLinuxSampler returns a LinuxSampler reading the host's zones and fans.
func NewLinuxSampler() *LinuxSampler {
	return &LinuxSampler{zones: host.ThermalZones, fans: host.Fans}
}

// NewLinuxSamplerAt returns a LinuxSampler reading zones from the sysfs
// thermal class at baseDir, and no fans: a test's mock tree.
func NewLinuxSamplerAt(baseDir string) *LinuxSampler {
	return &LinuxSampler{zones: func() ([]host.ThermalZone, error) { return host.ThermalZonesAt(baseDir) }}
}

// Sample reads every thermal zone, by zone ID, and the fans. Zones with an
// unreadable temperature are skipped.
func (s *LinuxSampler) Sample() (ThermalSnapshot, error) {
	hz, err := s.zones()
	if err != nil {
		return ThermalSnapshot{Timestamp: host.Now()}, err
	}
	var zones []ZoneReading
	for _, z := range hz {
		var trips []TripPoint
		for _, tp := range z.Trips {
			trips = append(trips, TripPoint{Type: tp.Type, TempC: tp.TempC})
		}
		zones = append(zones, ZoneReading{ZoneID: z.ID, Label: z.Label, TempC: z.TempC, TripPoints: trips})
	}
	var fans []host.Fan
	if s.fans != nil {
		fans = s.fans()
	}
	return ThermalSnapshot{Zones: zones, Fans: fans, Timestamp: host.Now()}, nil
}
