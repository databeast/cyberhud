package attract_matrix

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// cyclePeak is the midpoint of the 45s rain intensity cycle, where the
// "CYBERHUD" splash shows.
const cyclePeak = 22500 * time.Millisecond

// cyclePeakInterval returns the frame interval that lands the last of frames
// renders on the cycle peak. The cycle starts on the first frame, so the last
// frame is frames-1 intervals later. The rain itself caps each step at its
// stall limit, so the columns advance a normal few frames' worth.
func cyclePeakInterval(frames int) time.Duration {
	if frames < 2 {
		return snapshot.DefaultFrameInterval
	}
	return cyclePeak / time.Duration(frames-1)
}

// peakOptions land a still on the cycle peak: seven frames on a fast panel,
// one on a slow one.
func peakOptions(c style.Capability) []snapshot.SnapshotOption {
	frames := 7
	if !c.Fast() {
		frames = 1
	}
	return []snapshot.SnapshotOption{
		snapshot.WithFrameCount(frames),
		snapshot.WithFrameInterval(cyclePeakInterval(frames)),
	}
}

// snapshotMode is matrix's snapshots: every style at the cycle peak, and the
// standard GIF styles animated for five seconds, long enough for the slow
// rain to show columns falling the full panel.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromStyles(SnapshotStyles())
	return snapshot.Mode{
		ID:      "attract_matrix",
		Styles:  styles,
		Reset:   ResetDerivedCaches,
		Prepare: func(snapshot.StyleInfo) func() { return func() { SetPolicy(DefaultPolicy()) } },
		Options: func(s snapshot.StyleInfo) []snapshot.SnapshotOption { return peakOptions(s.Capability) },
		GIFs: snapshot.StandardGIFs(styles,
			snapshot.WithFrameCount(int(5*time.Second/snapshot.DefaultGIFInterval)),
			snapshot.WithPreRender(func() { SetPolicy(DefaultPolicy()) }),
		),
	}
}

// showcasePolicies are the policy variations the showcase renders, by name.
var showcasePolicies = []struct {
	name   string
	policy Policy
}{
	{"default", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 16, Density: 1.0, ShowBackground: false}},
	{"sparse", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 8, Density: 0.3, ShowBackground: false}},
	{"background", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 16, Density: 1.0, ShowBackground: true}},
	{"short-trails", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 4, Density: 1.0, ShowBackground: false}},
}

// showcaseMode is every showcase policy on every showcase panel, named
// <panel>_<policy>, in snapshots/showcase.
func showcaseMode() snapshot.Mode {
	panels := []snapshot.StyleInfo{
		{Name: "240x135_color", Width: 240, Height: 135, Capability: style.ColorFast},
		{Name: "320x240_color", Width: 320, Height: 240, Capability: style.ColorFast},
		{Name: "128x64_mono", Width: 128, Height: 64, Capability: style.MonoFast},
		{Name: "296x128_mono_slow", Width: 296, Height: 128, Capability: style.MonoSlow},
	}
	policies := map[string]Policy{}
	var styles []snapshot.StyleInfo
	for _, pc := range showcasePolicies {
		for _, pan := range panels {
			pan.Name += "_" + pc.name
			policies[pan.Name] = pc.policy
			styles = append(styles, pan)
		}
	}
	return snapshot.Mode{
		ID:     "attract_matrix",
		Dir:    filepath.Join(snapshot.DefaultDir, "showcase"),
		Styles: styles,
		Reset:  ResetDerivedCaches,
		Prepare: func(s snapshot.StyleInfo) func() {
			p := policies[s.Name]
			return func() { SetPolicy(p) }
		},
		Options: func(s snapshot.StyleInfo) []snapshot.SnapshotOption { return peakOptions(s.Capability) },
	}
}

func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshotMode())
	t.Run("showcase", func(t *testing.T) { snapshot.Run(t, showcaseMode()) })
}

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
