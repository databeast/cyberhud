package usb

import (
	"log"
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/modes/usb/source"

	"github.com/databeast/cyberhud/runtime/host"
)

const (
	defaultScanRoot     = host.USBRoot
	defaultPollInterval = 500 * time.Millisecond
)

var monitorState = struct {
	sync.Mutex
	known        map[string]source.DeviceInfo
	snapshot     Snapshot
	lastScanAt   time.Time
	scanRoot     string
	pollInterval time.Duration
	events       chan struct{}
	initOnce     sync.Once
	instant      bool
	now          func() time.Time
}{
	known:        map[string]source.DeviceInfo{},
	scanRoot:     defaultScanRoot,
	pollInterval: defaultPollInterval,
	events:       make(chan struct{}, 1),
	now:          time.Now,
}

// SnapshotNow returns the latest USB bench snapshot, refreshing from sysfs when stale.
func SnapshotNow() Snapshot {
	refresh()
	monitorState.Lock()
	defer monitorState.Unlock()
	return monitorState.snapshot
}

func refresh() {
	initMonitor()

	p := policy.Get()
	monitorState.Lock()
	defer monitorState.Unlock()
	now := monitorState.now()
	force := drainEventsLocked()
	monitorState.pollInterval = p.Poll
	if !force && !monitorState.lastScanAt.IsZero() && now.Sub(monitorState.lastScanAt) < monitorState.pollInterval {
		return
	}
	curr, _ := source.ScanDevices(p)
	nextKnown, nextSnapshot, changed := source.Transition(monitorState.known, curr, monitorState.snapshot, now)
	if applyHoldPolicy(&nextSnapshot, now, p) {
		changed = true
	}
	if changed {
		nextSnapshot.Sequence = monitorState.snapshot.Sequence + 1
	} else {
		nextSnapshot.Sequence = monitorState.snapshot.Sequence
	}
	monitorState.known = nextKnown
	monitorState.snapshot = nextSnapshot
	monitorState.lastScanAt = now
}

func initMonitor() {
	monitorState.initOnce.Do(func() {
		err := source.StartInstantMonitor(monitorState.scanRoot, monitorState.events)
		if err != nil {
			log.Printf("usb mode: instant monitoring unavailable (%v); using polling fallback", err)
			return
		}
		monitorState.Lock()
		monitorState.instant = true
		monitorState.Unlock()
		log.Printf("usb mode: instant monitoring enabled on %s", monitorState.scanRoot)
	})
}

func drainEventsLocked() bool {
	forced := false
	for {
		select {
		case <-monitorState.events:
			forced = true
		default:
			return forced
		}
	}
}

// forceRescan makes the next refresh scan at once.
func forceRescan() {
	monitorState.Lock()
	monitorState.lastScanAt = time.Time{}
	monitorState.Unlock()
	select {
	case monitorState.events <- struct{}{}:
	default:
	}
}

func displayName(info source.DeviceInfo) string {
	name := strings.TrimSpace(info.Manufacturer + " " + info.Product)
	if name != "" {
		return name
	}
	if info.Product != "" {
		return info.Product
	}
	return "Unknown USB Device"
}

func safeValue(v, fallback string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return fallback
	}
	return v
}
