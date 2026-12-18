package attract_waveform

import (
	"testing"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() { SetPolicy(DefaultPolicy()) }

// snapshotMode is waveform's snapshots: every style a few frames in (one
// frame on a slow panel), and the standard GIF styles animated.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:              "attract_waveform",
		Styles:          snapshot.FromStyles(SnapshotStyles()),
		GalleryFragment: true,
		Prepare:         func(snapshot.StyleInfo) func() { return defaultPolicy },
		Options:         snapshot.FramesByRefresh(5, 1),
		GIFs:            snapshot.StandardGIFs(snapshot.FromRegistry(waveformRegistry), snapshot.WithPreRender(defaultPolicy)),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
