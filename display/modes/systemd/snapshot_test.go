package systemd_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSystemdStylePins guards the snapshot tests: systemd has no sub-styles,
// so each style's own panel alone must select it.
func TestSystemdStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "systemd", systemd.SystemdRegistryExported)
}

// snapshotMode is systemd's snapshots: every style on a boot frozen
// partway, and a whole scripted boot as GIFs.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(systemd.SystemdRegistryExported)
	// One GIF per layout form and per animated panel class: full ladder on
	// color, grayscale and mono, the focus form on a strip and a narrow
	// portrait, and the pips-only form on an LED matrix.
	gifs := snapshot.StandardGIFs(styles, bootGIFOptions()...)
	for _, n := range []string{"color-fast-128x32", "mono-fast-32x128", "color-fast-13x9"} {
		gifs = append(gifs, snapshot.GIFSpec{Style: n, Options: bootGIFOptions()})
	}
	return snapshot.Mode{
		ID:     "systemd",
		Styles: styles,
		Reset: func() {
			systemd.SetPolicy(systemd.DefaultPolicy())
			source.ResetState()
			source.SetScript(midBootScript)
		},
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			// Long enough for the entrance animation to settle, on a frame where
			// the active rung's blinking marker is lit.
			return []snapshot.SnapshotOption{snapshot.WithFrameCount(40)}
		},
		GIFs: gifs,
	}
}

func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(func() { source.SetScript(nil) })
	snapshot.Run(t, snapshotMode())
}

func TestSnapshotsGIF(t *testing.T) {
	t.Cleanup(func() { source.SetScript(nil) })
	snapshot.RunGIFs(t, snapshotMode())
}

// midBootScript is a boot frozen partway: the first two targets reached, basic
// activating, the rest pending. Stills show the in-progress state, which is the
// state the mode exists for, rather than whatever the build host reports.
func midBootScript(time.Time) source.Sample {
	return source.Sample{
		Desired: "multi-user.target",
		Loading: "basic.target",
		Stages: []source.StageState{
			source.StageDone, source.StageDone, source.StageActive,
			source.StagePending, source.StagePending,
		},
		Uptime: 4200 * time.Millisecond,
	}
}

// Boot timeline for the animated snapshot, relative to the snapshot clock's
// start. cyberhud comes up 3.1s after the kernel, with local-fs already reached.
var (
	bootUptimeAtStart = 3100 * time.Millisecond
	// stageDone[i] is when ladder rung i is reached; it is active from the
	// previous rung's time until then.
	stageDone = []time.Duration{
		0,
		900 * time.Millisecond,
		2000 * time.Millisecond,
		3300 * time.Millisecond,
		4400 * time.Millisecond,
	}
)

// scriptedBoot plays the boot timeline against the frame instant.
func scriptedBoot(now time.Time) source.Sample {
	at := now.Sub(snapshot.FrameClockStart)
	s := source.Sample{Desired: "multi-user.target", Uptime: bootUptimeAtStart + at}
	s.Stages = make([]source.StageState, len(stageDone))
	for i, done := range stageDone {
		var prev time.Duration
		if i > 0 {
			prev = stageDone[i-1]
		}
		switch {
		case at >= done:
			s.Stages[i] = source.StageDone
		case at >= prev:
			s.Stages[i] = source.StageActive
			s.Loading = []string{"local-fs.target", "sysinit.target", "basic.target", "network.target", "multi-user.target"}[i]
		}
	}
	if last := stageDone[len(stageDone)-1]; at >= last {
		s.Complete = true
		s.BootTime = bootUptimeAtStart + last
	}
	return s
}

// bootGIFOptions record a whole scripted boot: the entrance, each target
// resolving as it is reached, the live T+ counter, the boot time resolving
// on completion, and the start of the fade-out at the end of the hold. The
// capture stops just before the runtime would hand the region on.
func bootGIFOptions() []snapshot.SnapshotOption {
	capture := stageDone[len(stageDone)-1] + source.BootHold - 400*time.Millisecond
	return []snapshot.SnapshotOption{
		snapshot.WithFrameCount(int(capture / snapshot.DefaultGIFInterval)),
		snapshot.WithReset(func() {
			source.ResetState()
			source.SetScript(scriptedBoot)
		}),
		snapshot.WithPreRender(func() { systemd.SetPolicy(systemd.DefaultPolicy()) }),
	}
}
