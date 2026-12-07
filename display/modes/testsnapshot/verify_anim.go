package testsnapshot

import (
	"image/gif"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// decodeGIF opens and fully decodes an animated GIF, calling t.Fatal on error.
func decodeGIF(t *testing.T, gifPath string) *gif.GIF {
	t.Helper()

	f, err := os.Open(gifPath)
	if err != nil {
		if os.IsNotExist(err) {
			t.Fatalf("snapshottest: GIF not found at %q", gifPath)
		}
		t.Fatalf("snapshottest: GIF decode failed for %q: %v", gifPath, err)
	}
	defer f.Close()

	anim, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatalf("snapshottest: GIF decode failed for %q: %v", gifPath, err)
	}
	return anim
}

// gifName returns the basename of a GIF path for error messages.
func gifName(gifPath string) string {
	return strings.TrimSuffix(filepath.Base(gifPath), filepath.Ext(gifPath))
}

// VerifyAnimation asserts the GIF decodes, has the expected frame count, every
// frame has the expected dimensions, and at least one frame is non-blank.
//
// It does not assert that frames differ: a static mode legitimately produces
// identical frames, and that is a correct recording of the hardware.
func VerifyAnimation(t *testing.T, res AnimationResult, wantW, wantH int) {
	t.Helper()

	anim := decodeGIF(t, res.Path)
	name := gifName(res.Path)

	if len(anim.Image) != res.Frames {
		t.Fatalf("snapshottest: frame count mismatch for %q: want %d, got %d", name, res.Frames, len(anim.Image))
	}
	if anim.Config.Width != wantW || anim.Config.Height != wantH {
		t.Fatalf("snapshottest: dimensions mismatch for %q: want %dx%d, got %dx%d",
			name, wantW, wantH, anim.Config.Width, anim.Config.Height)
	}

	nonBlank := false
	for i, frame := range anim.Image {
		b := frame.Bounds()
		if b.Dx() != wantW || b.Dy() != wantH {
			t.Fatalf("snapshottest: frame %d of %q is %dx%d, want %dx%d", i+1, name, b.Dx(), b.Dy(), wantW, wantH)
		}
		if nonBlank {
			continue
		}
		for _, idx := range frame.Pix {
			r, g, bl, _ := frame.Palette[idx].RGBA()
			if r != 0 || g != 0 || bl != 0 {
				nonBlank = true
				break
			}
		}
	}
	if !nonBlank {
		t.Fatalf("snapshottest: %q produced blank output in every frame", name)
	}
}
