package attract_starfield_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_starfield"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() { attract_starfield.SetPolicy(attract_starfield.DefaultPolicy()) }

// snapshotMode is starfield's snapshots: every style a few frames in (one
// frame on a slow panel), and the standard GIF styles animated.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromStyles(attract_starfield.SnapshotStyles())
	return snapshot.Mode{
		ID:              "attract_starfield",
		Styles:          styles,
		GalleryFragment: true,
		Prepare:         func(snapshot.StyleInfo) func() { return defaultPolicy },
		Options:         snapshot.FramesByRefresh(5, 1),
		GIFs:            snapshot.StandardGIFs(styles, snapshot.WithPreRender(defaultPolicy)),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
