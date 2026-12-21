package testicons

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSnapshotsPNG renders the icon sheet on a mono, a square and a
// landscape panel at a fixed instant.
func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(func() { nowFunc = time.Now })
	snapshot.Run(t, snapshot.Mode{
		ID: "testicons",
		Styles: []snapshot.StyleInfo{
			{Name: "mono-fast-128x64", Width: 128, Height: 64, Capability: style.MonoFast},
			{Name: "color-fast-240x240", Width: 240, Height: 240, Capability: style.ColorFast},
			{Name: "color-fast-320x240", Width: 320, Height: 240, Capability: style.ColorFast},
		},
		GalleryFragment: true,
		Reset:           func() { nowFunc = time.Now },
		Prepare: func(snapshot.StyleInfo) func() {
			return func() { nowFunc = func() time.Time { return time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC) } }
		},
	})
}
