package attract_popsquares

import (
	"image/gif"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// gifFramesIdentical reports whether every frame of the GIF at path shows the
// same pixels.
func gifFramesIdentical(t *testing.T, path string) bool {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	anim, err := gif.DecodeAll(f)
	if err != nil {
		t.Fatal(err)
	}
	first := anim.Image[0]
	for _, frame := range anim.Image[1:] {
		for i, idx := range frame.Pix {
			if frame.Palette[idx] != first.Palette[first.Pix[i]] {
				return false
			}
		}
	}
	return true
}

func TestSnapshotPanelCapabilities(t *testing.T) {
	tests := []struct {
		name     string
		category snapshot.DisplayCategory
		width    int
		height   int
		color    bool
		slow     bool
	}{
		{"color-slow-300x400", snapshot.CategoryColorSlow, 300, 400, true, true},
		{"grayscale-slow-300x400", snapshot.CategoryGrayscaleSlow, 300, 400, false, true},
		{"mono-slow-300x400", snapshot.CategoryMonoSlow, 300, 400, false, true},
		{"color-fast-240x240", snapshot.CategoryColor, 240, 240, true, false},
		{"grayscale-fast-240x240", snapshot.CategoryGrayscale, 240, 240, false, false},
		{"mono-fast-128x64", snapshot.CategoryMono, 128, 64, false, false},
	}

	oldPolicy := GetPolicy()
	t.Cleanup(func() { SetPolicy(oldPolicy) })

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			category := snapshot.CategoryForName(tt.name)
			if category != tt.category {
				t.Fatalf("category = %v, want %v", category, tt.category)
			}
			opts := []snapshot.SnapshotOption{
				snapshot.WithMode("attract_popsquares"),
				snapshot.WithDimensions(tt.width, tt.height),
				snapshot.WithDisplayCategory(category),
				snapshot.WithOutputDir(t.TempDir()),
				snapshot.WithBasename(tt.name),
				snapshot.WithPreRender(func() { SetPolicy(DefaultPolicy()) }),
			}

			// Slow-refresh panels show one frozen frame; fast panels animate.
			// Observe that through the pipeline: record a few frames well
			// apart and check whether any of them differ.
			anim := snapshot.RenderAnimation(t, append(opts,
				snapshot.WithFrameCount(5),
				snapshot.WithFrameInterval(500*time.Millisecond),
			)...)
			if frozen := gifFramesIdentical(t, anim.Path); frozen != tt.slow {
				t.Fatalf("frozen across frames = %t, want %t (slow-refresh panel = %t)", frozen, tt.slow, tt.slow)
			}

			path := snapshot.RenderSnapshot(t, append(opts, snapshot.WithFrameCount(1))...)
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(f)
			closeErr := f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if closeErr != nil {
				t.Fatal(closeErr)
			}
			colored := false
			bounds := img.Bounds()
			for y := bounds.Min.Y; y < bounds.Max.Y && !colored; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					r, g, b, _ := img.At(x, y).RGBA()
					if r != g || g != b {
						colored = true
						break
					}
				}
			}
			if colored != tt.color {
				t.Fatalf("snapshot contains color = %t, want %t", colored, tt.color)
			}
		})
	}
}

// defaultPolicy puts the mode in its default policy.
func defaultPolicy() { SetPolicy(DefaultPolicy()) }

// snapshotMode is popsquares' snapshots: every style a few frames in (one
// frame on a slow panel), and the standard GIF styles animated for six
// seconds: popsquares is calm by design, and that shows several pulses rise
// and ease back.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(popsquaresRegistry)
	return snapshot.Mode{
		ID:              "attract_popsquares",
		Styles:          styles,
		GalleryFragment: true,
		Prepare:         func(snapshot.StyleInfo) func() { return defaultPolicy },
		Options:         snapshot.FramesByRefresh(5, 1),
		GIFs: snapshot.StandardGIFs(styles,
			snapshot.WithFrameCount(int(6*time.Second/snapshot.DefaultGIFInterval)),
			snapshot.WithPreRender(defaultPolicy),
		),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
