package storage_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/storage"
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/runtime/host"
)

// TestStorageSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestStorageSubstylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "storage", storage.StorageRegistry)
}

// snapshotOutputDir is the persistent directory where storage snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// testStorageSnapshot returns a deterministic StorageSnapshot for rendering,
// spanning the full green→amber→red usage range so colored bars are exercised.
func testStorageSnapshot() storage.StorageSnapshot {
	gib := uint64(1024 * 1024 * 1024)
	return storage.StorageSnapshot{
		Mounts: []storage.MountUsage{
			{Mountpoint: "/", Device: "/dev/mmcblk0p2", Fstype: "ext4",
				TotalBytes: 58 * gib, UsedBytes: 54 * gib, FreeBytes: 4 * gib,
				Read: 1258291, Write: 16777216, RatesKnown: true,
				ReadHistory: testRateHistory(1_000_000, 0), WriteHistory: testRateHistory(6_000_000, 2)},
			{Mountpoint: "/boot", Device: "/dev/mmcblk0p1", Fstype: "vfat",
				TotalBytes: 256 * gib / 1024, UsedBytes: 160 * gib / 1024, FreeBytes: 96 * gib / 1024},
			{Mountpoint: "/mnt/data", Device: "/dev/sda1", Fstype: "ext4",
				TotalBytes: 931 * gib, UsedBytes: 210 * gib, FreeBytes: 721 * gib},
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


func dimensionsFromRequirements(reqs style.SurfaceRequirements) (int, int) {
	width, height := reqs.MinWidth, reqs.MinHeight
	if width == 0 {
		width = reqs.PreferredWidth
	}
	if height == 0 {
		height = reqs.PreferredHeight
	}
	if width == 0 {
		width = 240
	}
	if height == 0 {
		height = 240
	}
	return width, height
}

// TestStoragePNGSnapshots enumerates all registered storage styles and renders
// one deterministic PNG for each through the production snapshot pipeline.
func TestStoragePNGSnapshots(t *testing.T) {
	styles := storage.StorageRegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("storage registry contains zero styles")
	}

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	snap := testStorageSnapshot()

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			width, height := dimensionsFromRequirements(reqs)

			p := storage.DefaultPolicy()
			p.Substyle = style.SubstyleOf(s.Name())

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("storage"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					storage.SetPolicy(storage.DefaultPolicy())
					storage.ResetSnapshotState()
				}),
				testsnapshot.WithPreRender(func() {
					storage.SetPolicy(p)
					storage.UpdateSnapshot(snap)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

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

// TestStorageGIFSnapshots records the story on the square median panel: the
// root filesystem filling up and being cleared. The test owns the data: it
// stops the live sampler and feeds one scripted reading every
// framesPerReading frames. Runs after the PNG test, which clears the snapshot
// directory.
func TestStorageGIFSnapshots(t *testing.T) {
	const framesPerReading = 15 // two readings a second at 33 ms frames
	const name = "color-fast-240x240"
	p := storage.DefaultPolicy()
	p.Substyle = style.SubstyleOf(name)
	reset := func() {
		storage.SetPolicy(storage.DefaultPolicy())
		storage.ResetSnapshotState()
	}
	t.Cleanup(reset)
	testsnapshot.RenderGIFSet(t, "storage", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(storage.StorageRegistryEnumerate(), name),
		testsnapshot.WithFrameCount(framesPerReading*len(rootFill)),
		testsnapshot.WithReset(reset),
		testsnapshot.WithPreRender(func() {
			source.Deactivate() // the scripted readings replace the host's
			storage.SetPolicy(p)
			storage.UpdateSnapshot(storySnapshot(0))
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerReading == 0 {
				storage.UpdateSnapshot(storySnapshot(min(frame/framesPerReading, len(rootFill)-1)))
			}
		}),
	)
}
