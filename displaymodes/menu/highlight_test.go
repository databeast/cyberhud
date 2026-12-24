package menu_test

import (
	"crypto/sha256"
	"image/gif"
	"os"
	"testing"

	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// distinctFrames renders the menu on a 240x240 color panel for frames frames,
// with no input, and counts the distinct frames of the result.
func distinctFrames(t *testing.T, frames int) int {
	t.Helper()
	res := snapshot.RenderAnimation(t,
		snapshot.WithMode("menu"),
		snapshot.WithDimensions(240, 240),
		snapshot.WithDisplayCategory(snapshot.CategoryColor),
		snapshot.WithOutputDir(t.TempDir()),
		snapshot.WithFrameCount(frames),
		snapshot.WithAvailModes(listed()...),
	)
	f, err := os.Open(res.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	g, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[[32]byte]bool{}
	for _, im := range g.Image {
		seen[sha256.Sum256(im.Pix)] = true
	}
	return len(seen)
}

// TestIdleHighlightAnimates: with no input, the menu's selected row keeps
// moving under its default idle effect, and holds still with it off.
func TestIdleHighlightAnimates(t *testing.T) {
	t.Cleanup(func() { highlight.Decoration.Clear("menu") })

	if n := distinctFrames(t, 60); n < 2 {
		t.Errorf("default idle highlight: %d distinct frames, want the row to animate", n)
	}

	highlight.Decoration.Set("menu", string(highlight.KeyIdle), string(highlight.IdleNone))
	if n := distinctFrames(t, 60); n != 1 {
		t.Errorf("highlight_idle=none: %d distinct frames, want a still menu", n)
	}
}
