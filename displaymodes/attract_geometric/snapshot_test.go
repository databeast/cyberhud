package attract_geometric

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() { SetPolicy(DefaultPolicy()) }

// snapshotMode is geometric's snapshots: every style at the end of the GIFs'
// three seconds (fast panels start empty and fade their clusters in; slow
// panels render their settled frame immediately), and the standard GIF
// styles animated.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromStyles(SnapshotStyles())
	return snapshot.Mode{
		ID:              "attract_geometric",
		Styles:          styles,
		GalleryFragment: true,
		Prepare:         func(snapshot.StyleInfo) func() { return defaultPolicy },
		Options: func(s snapshot.StyleInfo) []snapshot.SnapshotOption {
			frames := int(3 * time.Second / snapshot.DefaultGIFInterval)
			if !s.Capability.Fast() {
				frames = 1
			}
			return []snapshot.SnapshotOption{
				snapshot.WithFrameCount(frames),
				snapshot.WithFrameInterval(snapshot.DefaultGIFInterval),
			}
		},
		GIFs: snapshot.StandardGIFs(styles, snapshot.WithPreRender(defaultPolicy)),
	}
}

func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(defaultPolicy)
	snapshot.Run(t, snapshotMode())
}

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
