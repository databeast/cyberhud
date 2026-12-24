package source

import (
	"github.com/databeast/cyberhud/runtime/host"
)

// RateIntervalMS is how often block-device counters are read for transfer
// rates. It is independent of refresh_ms: one /proc/diskstats read is cheap,
// and a rate averaged over a slow usage interval would flatten every burst.
const RateIntervalMS = 1000

// RateHistoryLen is how many rate samples each device keeps: one minute at
// RateIntervalMS. History lives only while the mode is active.
const RateHistoryLen = 60

// rateTracker turns successive block-device readings into current rates and
// a short history per device. It belongs to one sampling loop.
type rateTracker struct {
	prev  host.DiskState
	now   map[host.DeviceID]host.DiskRate
	read  map[host.DeviceID][]host.BytesPerSecond
	write map[host.DeviceID][]host.BytesPerSecond
}

func newRateTracker() *rateTracker {
	return &rateTracker{
		read:  map[host.DeviceID][]host.BytesPerSecond{},
		write: map[host.DeviceID][]host.BytesPerSecond{},
	}
}

// observe records a new counter reading. The first reading only primes the
// tracker; each later one adds a rate sample per device. Devices that
// disappeared lose their history.
func (t *rateTracker) observe(curr host.DiskState) {
	rates := host.DiskRates(t.prev, curr)
	t.prev = curr
	if rates == nil {
		return
	}
	t.now = rates
	for id, r := range rates {
		t.read[id] = appendCapped(t.read[id], r.Read)
		t.write[id] = appendCapped(t.write[id], r.Write)
	}
	for id := range t.read {
		if _, ok := rates[id]; !ok {
			delete(t.read, id)
			delete(t.write, id)
		}
	}
}

// apply returns snap with each mount's current rates and history filled in
// from its block device, and the physical disks built from those mounts with
// the rates of the whole disk. Mounts are copied; snap is not modified.
func (t *rateTracker) apply(snap StorageSnapshot) StorageSnapshot {
	out := snap
	out.Mounts = make([]MountUsage, len(snap.Mounts))
	for i, m := range snap.Mounts {
		if r, ok := t.now[m.Dev]; ok {
			m.Read, m.Write, m.RatesKnown = r.Read, r.Write, true
			m.ReadHistory = append([]host.BytesPerSecond(nil), t.read[m.Dev]...)
			m.WriteHistory = append([]host.BytesPerSecond(nil), t.write[m.Dev]...)
		}
		out.Mounts[i] = m
	}
	out.Disks = disksOf(out.Mounts)
	for i := range out.Disks {
		d := &out.Disks[i]
		if r, ok := t.now[d.Disk]; ok {
			d.Read, d.Write, d.RatesKnown = r.Read, r.Write, true
			d.ReadHistory = append([]host.BytesPerSecond(nil), t.read[d.Disk]...)
			d.WriteHistory = append([]host.BytesPerSecond(nil), t.write[d.Disk]...)
		}
	}
	return out
}

// appendCapped appends v, keeping at most RateHistoryLen samples, oldest first.
func appendCapped(s []host.BytesPerSecond, v host.BytesPerSecond) []host.BytesPerSecond {
	s = append(s, v)
	if over := len(s) - RateHistoryLen; over > 0 {
		s = append(s[:0], s[over:]...)
	}
	return s
}
