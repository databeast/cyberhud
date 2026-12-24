package source

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

type fakeSampler struct {
	snap  StorageSnapshot
	calls int
}

func (f *fakeSampler) Sample(showAll bool) (StorageSnapshot, error) {
	f.calls++
	return f.snap, nil
}

func (f *fakeSampler) ReadDisks() host.DiskState { return host.DiskState{} }

func TestSortMountsRootFirstThenMostUsed(t *testing.T) {
	mounts := []MountUsage{
		{Mountpoint: "/mnt/b", TotalBytes: 100, UsedBytes: 50},
		{Mountpoint: "/mnt/a", TotalBytes: 100, UsedBytes: 50},
		{Mountpoint: "/boot", TotalBytes: 100, UsedBytes: 90},
		{Mountpoint: "/", TotalBytes: 100, UsedBytes: 10},
	}
	sortMounts(mounts)
	want := []string{"/", "/boot", "/mnt/a", "/mnt/b"}
	for i, w := range want {
		if mounts[i].Mountpoint != w {
			t.Fatalf("position %d = %q, want %q (order %v)", i, mounts[i].Mountpoint, w, mounts)
		}
	}
}

func TestMountUsagePercentClamps(t *testing.T) {
	cases := []struct {
		m    MountUsage
		want float64
	}{
		{MountUsage{}, 0},
		{MountUsage{TotalBytes: 200, UsedBytes: 50}, 0.25},
		{MountUsage{TotalBytes: 100, UsedBytes: 150}, 1},
	}
	for _, c := range cases {
		if got := c.m.Percent(); got != c.want {
			t.Errorf("Percent(%+v) = %v, want %v", c.m, got, c.want)
		}
	}
}

// Two regions showing storage share one loop; the first to leave must not
// stop sampling for the other.
func TestLoopStopsWithLastHolder(t *testing.T) {
	t.Cleanup(func() { Deactivate(); Deactivate(); UpdateSnapshot(StorageSnapshot{}) })

	f := &fakeSampler{}
	refresh := func() time.Duration { return time.Minute }
	showAll := func() bool { return false }
	running := func() bool {
		loopState.Lock()
		defer loopState.Unlock()
		return loopState.stopCh != nil
	}

	ActivateWith(f, refresh, showAll)
	ActivateWith(f, refresh, showAll)
	Deactivate()
	if !running() {
		t.Fatal("loop stopped while a region still holds it")
	}
	Deactivate()
	if running() {
		t.Fatal("loop still running after the last holder left")
	}
	Deactivate() // no holder: no-op, must not go negative
	ActivateWith(f, refresh, showAll)
	if !running() {
		t.Fatal("loop did not restart after an extra Deactivate")
	}
}

func TestActivatePrimesSnapshotAndIsIdempotent(t *testing.T) {
	t.Cleanup(func() { Deactivate(); UpdateSnapshot(StorageSnapshot{}) })
	UpdateSnapshot(StorageSnapshot{})

	f := &fakeSampler{snap: StorageSnapshot{
		Mounts:    []MountUsage{{Mountpoint: "/", TotalBytes: 100, UsedBytes: 40}},
		Timestamp: time.Unix(1, 0),
	}}
	refresh := func() time.Duration { return time.Minute }
	showAll := func() bool { return false }

	ActivateWith(f, refresh, showAll)
	if got := CurrentSnapshot(); len(got.Mounts) != 1 || got.Mounts[0].Mountpoint != "/" {
		t.Fatalf("snapshot not primed on activation: %+v", got)
	}
	ActivateWith(f, refresh, showAll)
	if f.calls != 1 {
		t.Fatalf("second ActivateWith sampled again: %d calls, want 1", f.calls)
	}

	Deactivate()
	Deactivate() // idempotent
	ActivateWith(f, refresh, showAll)
	if f.calls != 2 {
		t.Fatalf("reactivation after Deactivate: %d calls, want 2", f.calls)
	}
}

// A stored refresh at or below zero is the default; any other is clamped to
// MinRefresh..MaxRefresh.
func TestRefreshNormalize(t *testing.T) {
	norm := refreshCodec().Normalize
	ms := time.Millisecond
	cases := map[time.Duration]time.Duration{
		-5 * ms: DefaultRefresh, 0: DefaultRefresh, 100 * ms: MinRefresh,
		5000 * ms: 5000 * ms, 999999 * ms: MaxRefresh,
	}
	for in, want := range cases {
		if got := norm(in, DefaultRefresh); got != want {
			t.Errorf("Normalize(%v) = %v, want %v", in, got, want)
		}
	}
}
