package source

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

func diskAt(t0 time.Time, secs int, counters map[host.DeviceID]host.DiskCounters) host.DiskState {
	return host.DiskState{At: t0.Add(time.Duration(secs) * time.Second), Devices: counters}
}

func TestRateTrackerRatesAndHistory(t *testing.T) {
	root := host.DeviceID{Major: 179, Minor: 2}
	t0 := time.Unix(1000, 0)
	tr := newRateTracker()
	usage := StorageSnapshot{Mounts: []MountUsage{
		{Mountpoint: "/", Dev: root},
		{Mountpoint: "/nfs"}, // no block device
	}}

	tr.observe(diskAt(t0, 0, map[host.DeviceID]host.DiskCounters{root: {}}))
	if got := tr.apply(usage); got.Mounts[0].RatesKnown {
		t.Fatalf("rates known after one reading: %+v", got.Mounts[0])
	}

	tr.observe(diskAt(t0, 1, map[host.DeviceID]host.DiskCounters{root: {ReadBytes: 1000, WrittenBytes: 4000}}))
	tr.observe(diskAt(t0, 2, map[host.DeviceID]host.DiskCounters{root: {ReadBytes: 1500, WrittenBytes: 4000}}))
	got := tr.apply(usage)
	m := got.Mounts[0]
	if !m.RatesKnown || m.Read != 500 || m.Write != 0 {
		t.Fatalf("current rates = %+v, want read 500 write 0", m)
	}
	if len(m.ReadHistory) != 2 || m.ReadHistory[0] != 1000 || m.ReadHistory[1] != 500 {
		t.Fatalf("read history = %v, want [1000 500]", m.ReadHistory)
	}
	if len(m.WriteHistory) != 2 || m.WriteHistory[0] != 4000 || m.WriteHistory[1] != 0 {
		t.Fatalf("write history = %v, want [4000 0]", m.WriteHistory)
	}
	if got.Mounts[1].RatesKnown {
		t.Fatalf("mount without a block device has rates: %+v", got.Mounts[1])
	}
	if usage.Mounts[0].RatesKnown {
		t.Fatal("apply modified its input")
	}
}

func TestRateTrackerHistoryIsCapped(t *testing.T) {
	dev := host.DeviceID{Major: 8}
	t0 := time.Unix(1000, 0)
	tr := newRateTracker()
	for i := 0; i <= RateHistoryLen+10; i++ {
		tr.observe(diskAt(t0, i, map[host.DeviceID]host.DiskCounters{dev: {ReadBytes: uint64(i) * 100}}))
	}
	if n := len(tr.read[dev]); n != RateHistoryLen {
		t.Fatalf("history length %d, want %d", n, RateHistoryLen)
	}
}

func TestRateTrackerDropsVanishedDevice(t *testing.T) {
	a, b := host.DeviceID{Major: 8, Minor: 1}, host.DeviceID{Major: 8, Minor: 17}
	t0 := time.Unix(1000, 0)
	tr := newRateTracker()
	tr.observe(diskAt(t0, 0, map[host.DeviceID]host.DiskCounters{a: {}, b: {}}))
	tr.observe(diskAt(t0, 1, map[host.DeviceID]host.DiskCounters{a: {}, b: {}}))
	tr.observe(diskAt(t0, 2, map[host.DeviceID]host.DiskCounters{a: {}}))
	if _, ok := tr.read[b]; ok {
		t.Fatal("history kept for a device that disappeared")
	}
}
