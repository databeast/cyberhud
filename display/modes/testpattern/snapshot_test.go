package testpattern

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestSnapshotsPNG renders the test pattern on a mono, a square and a
// landscape panel.
func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshot.Mode{
		ID: "testpattern",
		Styles: []snapshot.StyleInfo{
			{Name: "mono-fast-128x64", Width: 128, Height: 64, Capability: style.MonoFast},
			{Name: "color-fast-240x240", Width: 240, Height: 240, Capability: style.ColorFast},
			{Name: "color-fast-320x240", Width: 320, Height: 240, Capability: style.ColorFast},
		},
		GalleryFragment: true,
	})
}
