package attract_cube

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// momentFrames is how many frames a still renders. The show's clock starts at
// its first frame, so the second frame, one interval later, is the moment the
// interval names.
const momentFrames = 2

// momentInterval is how far into its tumble a still is taken: the cube sits
// near its starting pose until then.
const momentInterval = 4 * time.Second

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() {
	if err := SetPolicy(DefaultPolicy()); err != nil {
		panic(err)
	}
}

// snapshotMode is the cube's snapshots: every style at a moment of its tumble
// (the second frame, on a slow panel too), and the standard GIF styles
// animated for four seconds, which covers the cube's slow tumble.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:              "attract_cube",
		Styles:          snapshot.FromRegistry(cubeRegistry),
		GalleryFragment: true,
		Reset:           defaultPolicy,
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{
				snapshot.WithFrameInterval(momentInterval),
				snapshot.WithFrameCount(momentFrames),
			}
		},
		GIFs: snapshot.StandardGIFs(snapshot.FromRegistry(cubeRegistry),
			snapshot.WithFrameCount(int(4*time.Second/snapshot.DefaultGIFInterval)),
			snapshot.WithPreRender(defaultPolicy),
		),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
