package attract_fireplace

import (
	"testing"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() { SetPolicy(DefaultPolicy()) }

// snapshotMode is the fireplace's snapshots: every style a few frames in (one
// frame on a slow panel), and the standard GIF styles animated.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(fireplaceRegistry)
	return snapshot.Mode{
		ID:              "attract_fireplace",
		Styles:          styles,
		GalleryFragment: true,
		Prepare:         func(snapshot.StyleInfo) func() { return defaultPolicy },
		Options:         snapshot.FramesByRefresh(5, 1),
		GIFs:            snapshot.StandardGIFs(styles, snapshot.WithPreRender(defaultPolicy)),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
