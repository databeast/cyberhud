package cycle

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSnapshotsPNG renders the placeholder cycle shows when it has no modes
// to run.
func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshot.Mode{
		ID:              "cycle",
		Styles:          []snapshot.StyleInfo{{Name: "mono-fast-128x64-placeholder", Width: 128, Height: 64, Capability: style.MonoFast}},
		GalleryFragment: true,
		Reset:           func() { SetPolicy(Policy{Interval: DefaultInterval}) },
	})
}
