package source

import (
	"errors"
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

func fixedMounts(mounts ...host.Mount) func(bool) ([]host.Mount, error) {
	return func(bool) ([]host.Mount, error) { return mounts, nil }
}

func TestHostSamplerConvertsAndOrders(t *testing.T) {
	dev := host.DeviceID{Major: 8, Minor: 1}
	s := hostSampler{
		readMounts: fixedMounts(
			host.Mount{Mountpoint: "/mnt/data", Device: "sda1", Fstype: "ext4", TotalBytes: 100, UsedBytes: 90, FreeBytes: 10, Label: "DATA", Dev: dev},
			host.Mount{Mountpoint: "/", Device: "mmcblk0p2", Fstype: "ext4", TotalBytes: 200, UsedBytes: 20, FreeBytes: 180},
		),
		readDisks: func() host.DiskState { return host.DiskState{} },
	}
	snap, err := s.Sample(false)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Mounts) != 2 || snap.Mounts[0].Mountpoint != "/" || snap.Mounts[1].Mountpoint != "/mnt/data" {
		t.Fatalf("unexpected order/content: %+v", snap.Mounts)
	}
	got := snap.Mounts[1]
	if got.Device != "sda1" || got.Fstype != "ext4" || got.TotalBytes != 100 || got.UsedBytes != 90 ||
		got.FreeBytes != 10 || got.Label != "DATA" || got.Dev != dev {
		t.Fatalf("fields not carried over: %+v", got)
	}
	if snap.Timestamp.IsZero() {
		t.Fatal("snapshot has no timestamp")
	}
}

func TestHostSamplerPropagatesReadError(t *testing.T) {
	boom := errors.New("boom")
	s := hostSampler{
		readMounts: func(bool) ([]host.Mount, error) { return nil, boom },
		readDisks:  func() host.DiskState { return host.DiskState{} },
	}
	if _, err := s.Sample(false); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want %v", err, boom)
	}
}

func TestSnapshotFocus(t *testing.T) {
	snap := StorageSnapshot{Mounts: []MountUsage{{Mountpoint: "/"}, {Mountpoint: "/mnt/data"}}}
	if m, ok := snap.Focus("/mnt/data"); !ok || m.Mountpoint != "/mnt/data" {
		t.Errorf("Focus(/mnt/data) = %+v, %v", m, ok)
	}
	if m, ok := snap.Focus(""); !ok || m.Mountpoint != "/" {
		t.Errorf("Focus(\"\") = %+v, %v; want first mount", m, ok)
	}
	if m, ok := snap.Focus("/gone"); !ok || m.Mountpoint != "/" {
		t.Errorf("Focus(/gone) = %+v, %v; want first mount", m, ok)
	}
	if _, ok := (StorageSnapshot{}).Focus("/"); ok {
		t.Error("Focus on an empty snapshot reported a mount")
	}
}
