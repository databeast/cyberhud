package storage_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/storage"
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// TestStorageSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestStorageSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "storage", storage.StorageRegistry)
}

// testStorageSnapshot returns a deterministic StorageSnapshot for rendering,
// spanning the full green→amber→red usage range so colored bars are exercised.
func testStorageSnapshot() storage.StorageSnapshot {
	gib := uint64(1024 * 1024 * 1024)
	sd := host.DiskInfo{Name: "mmcblk0", Disk: host.DeviceID{Major: 179}, Kind: host.DiskSD, Model: "SD64G", SizeBytes: 64 * gib}
	nvme := host.DiskInfo{Name: "nvme0n1", Disk: host.DeviceID{Major: 259}, Kind: host.DiskNVMe,
		Model: "Samsung 980 1TB", SizeBytes: 1000 * gib, Temp: 41.5, HasTemp: true}
	mounts := []storage.MountUsage{
		{Mountpoint: "/", Device: "/dev/mmcblk0p2", Fstype: "ext4", Disk: sd,
			TotalBytes: 58 * gib, UsedBytes: 54 * gib, FreeBytes: 4 * gib,
			Read: 1258291, Write: 16777216, RatesKnown: true,
			ReadHistory: testRateHistory(1_000_000, 0), WriteHistory: testRateHistory(6_000_000, 2)},
		{Mountpoint: "/boot", Device: "/dev/mmcblk0p1", Fstype: "vfat", Disk: sd,
			TotalBytes: 256 * gib / 1024, UsedBytes: 160 * gib / 1024, FreeBytes: 96 * gib / 1024},
		{Mountpoint: "/mnt/data", Device: "/dev/nvme0n1p1", Fstype: "ext4", Disk: nvme,
			TotalBytes: 931 * gib, UsedBytes: 210 * gib, FreeBytes: 721 * gib},
	}
	return storage.StorageSnapshot{
		Mounts: mounts,
		Disks: []storage.DiskUsage{
			{DiskInfo: sd, Read: 1258291, Write: 16777216, RatesKnown: true,
				ReadHistory: testRateHistory(1_000_000, 0), WriteHistory: testRateHistory(6_000_000, 2),
				Mounts: mounts[:2]},
			{DiskInfo: nvme, Read: 52428800, Write: 3145728, RatesKnown: true,
				ReadHistory: testRateHistory(40_000_000, 4), WriteHistory: testRateHistory(2_000_000, 7),
				Mounts: mounts[2:]},
		},
		Timestamp: time.Date(2024, 1, 15, 14, 30, 5, 0, time.UTC),
	}
}

// testRateHistory returns a deterministic minute of rate samples: a slow
// wave around base with periodic bursts, phase-shifted by phase.
func testRateHistory(base float64, phase int) []host.BytesPerSecond {
	out := make([]host.BytesPerSecond, 60)
	for i := range out {
		v := base * (1 + 0.5*float64((i+phase)%10)/10)
		if (i+phase)%17 == 0 {
			v *= 3
		}
		out[i] = host.BytesPerSecond(v)
	}
	return out
}

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is storage's snapshots: every style over three mounts
// spanning the green, amber and red usage range, and the story on the square
// median panel as a GIF: the root filesystem filling up and being cleared.
// The GIF owns the data: it stops the live sampler and feeds one scripted
// reading every framesPerReading frames.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "storage",
		Styles: snapshot.FromStyles(storage.StorageRegistryEnumerate()),
		Reset: func() {
			storage.SetPolicy(storage.DefaultPolicy())
			storage.ResetSnapshotState()
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			p := storage.DefaultPolicy()
			p.Substyle = s.Substyle
			return func() {
				storage.SetPolicy(p)
				storage.UpdateSnapshot(testStorageSnapshot())
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * len(rootFill)),
			snapshot.WithPreRender(func() {
				source.Deactivate() // the scripted readings replace the host's
				p := storage.DefaultPolicy()
				p.Substyle = ""
				storage.SetPolicy(p)
				storage.UpdateSnapshot(storySnapshot(0))
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerReading == 0 {
					storage.UpdateSnapshot(storySnapshot(min(frame/framesPerReading, len(rootFill)-1)))
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// rootFill is the story the GIF tells, as the root filesystem's percent used
// at each reading: a log storm fills it through amber into red, then the logs
// are rotated away and it drops back.
var rootFill = []float64{62, 68, 75, 82, 88, 93, 96, 98, 98, 85, 68, 63}

// storySnapshot is reading i of the story: the PNG's mounts with the root
// filesystem at rootFill[i].
func storySnapshot(i int) storage.StorageSnapshot {
	snap := testStorageSnapshot()
	root := &snap.Mounts[0]
	root.UsedBytes = uint64(float64(root.TotalBytes) * rootFill[i] / 100)
	root.FreeBytes = root.TotalBytes - root.UsedBytes
	snap.Timestamp = snap.Timestamp.Add(time.Duration(i) * time.Second)
	return snap
}
