package system_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/system"
	"github.com/databeast/cyberhud/displaymodes/system/source"
	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// bootFrames is the length of the boot GIF, in frames of bootStep.
const (
	bootFrames = 90
	bootStep   = 100 * time.Millisecond
)

// bootSnapshot is the host at frame n of its story: just up with no address,
// then it takes one, then a second, while its uptime ticks over.
func bootSnapshot(n int) source.SystemSnapshot {
	s := source.SystemSnapshot{
		Hostname: "cyberhud-pi",
		OSArch:   "linux/arm64",
		Uptime:   textfmt.Uptime(time.Duration(n/30) * time.Minute),
	}
	if n >= 25 {
		s.IPs = append(s.IPs, "192.168.1.42")
	}
	if n >= 55 {
		s.IPs = append(s.IPs, "10.8.0.2")
	}
	return s
}

// snapshotMode is the system snapshots: every style with its sub-style
// pinned, and the boot story on a color panel as a GIF.
func snapshotMode() snapshot.Mode {
	var frame int
	return snapshot.Mode{
		ID:     "system",
		Styles: snapshot.FromStyles(system.SystemRegistryEnumerate()),
		Reset: func() {
			system.SetPolicy(system.DefaultPolicy())
			system.ResetSnapshotForTest()
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { system.SetPolicy(system.Policy{Substyle: s.Substyle}) }
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(bootFrames),
			snapshot.WithFrameInterval(bootStep),
			snapshot.WithPreRender(func() {
				frame = 0
				system.SetSnapshotForTest(func() source.SystemSnapshot { return bootSnapshot(frame) })
			}),
			snapshot.WithBeforeFrame(func(n int) { frame = n }),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// TestSystemSubstylePins guards the snapshot test above: pinning a style's
// sub-style on its own panel must draw that style.
func TestSystemSubstylePins(t *testing.T) {
	t.Cleanup(func() { system.SetPolicy(system.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(system.SystemRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		system.SetPolicy(system.Policy{Substyle: sub})
		return system.BuildView(h, nil).StyleReport.Name
	})
}
