package attract_cube_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_cube"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// momentFrames is how many frames a moment snapshot renders. The show's clock
// starts at its first frame, so the second frame, one interval later, is the
// named moment.
const momentFrames = 2

// TestSnapshotsPNG samples the cube at moments of its tumble, in accent
// colors and on every panel class, and checks what each panel class shows.
// It renders with RenderSnapshot directly: its stills are moments, not
// styles.
func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(func() {
		if err := attract_cube.SetPolicy(attract_cube.DefaultPolicy()); err != nil {
			t.Error(err)
		}
	})
	outputDir := snapshot.OutputDir(t, snapshot.DefaultDir)
	var paths []string
	for _, size := range []struct{ width, height int }{
		{240, 240}, {320, 240}, {480, 320},
	} {
		for _, moment := range []struct {
			name     string
			interval time.Duration
		}{
			{"initial", time.Millisecond},
			{"2s", 2 * time.Second},
			{"4s", 4 * time.Second},
			{"8s", 8 * time.Second},
		} {
			name := fmt.Sprintf("color-fast-%dx%d-%s", size.width, size.height, moment.name)
			t.Run(name, func(t *testing.T) {
				path := snapshot.RenderSnapshot(t,
					snapshot.WithMode("attract_cube"),
					snapshot.WithDimensions(size.width, size.height),
					snapshot.WithDisplayCategory(snapshot.CategoryColor),
					snapshot.WithOutputDir(outputDir),
					snapshot.WithBasename(name),
					snapshot.WithFrameInterval(moment.interval),
					snapshot.WithFrameCount(momentFrames),
					snapshot.WithPreRender(func() {
						if err := attract_cube.SetPolicy(attract_cube.DefaultPolicy()); err != nil {
							t.Fatal(err)
						}
					}),
				)
				snapshot.VerifyAll(t, path, size.width, size.height)
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				img, err := png.Decode(f)
				if closeErr := f.Close(); closeErr != nil {
					t.Fatal(closeErr)
				}
				if err != nil {
					t.Fatal(err)
				}
				background := img.At(0, 0)
				different := 0
				for y := 0; y < size.height; y++ {
					for x := 0; x < size.width; x++ {
						if img.At(x, y) != background {
							different++
						}
					}
				}
				if different < size.width*size.height/100 {
					t.Fatalf("snapshot contains only %d non-background pixels", different)
				}
				paths = append(paths, path)
			})
		}
	}
	for _, sample := range []struct{ name, color string }{
		{"amber", "amber"}, {"red", "red"}, {"custom", "#8844ff"},
	} {
		t.Run(sample.name, func(t *testing.T) {
			path := snapshot.RenderSnapshot(t,
				snapshot.WithMode("attract_cube"),
				snapshot.WithDimensions(320, 240),
				snapshot.WithDisplayCategory(snapshot.CategoryColor),
				snapshot.WithOutputDir(outputDir),
				snapshot.WithBasename("color-fast-320x240-"+sample.name),
				snapshot.WithFrameInterval(4*time.Second),
				snapshot.WithFrameCount(momentFrames),
				snapshot.WithPreRender(func() {
					if err := attract_cube.SetPolicy(attract_cube.Policy{BaseColor: sample.color}); err != nil {
						t.Fatal(err)
					}
				}),
			)
			snapshot.VerifyAll(t, path, 320, 240)
			paths = append(paths, path)
		})
	}
	for _, sample := range []struct {
		name     string
		w, h     int
		category snapshot.DisplayCategory
		interval time.Duration
	}{
		{"grayscale-fast-128x64-initial", 128, 64, snapshot.CategoryGrayscale, time.Millisecond},
		{"grayscale-fast-128x64-4s", 128, 64, snapshot.CategoryGrayscale, 4 * time.Second},
		{"grayscale-fast-320x240-4s", 320, 240, snapshot.CategoryGrayscale, 4 * time.Second},
		{"grayscale-slow-128x64-initial", 128, 64, snapshot.CategoryGrayscaleSlow, time.Millisecond},
		{"grayscale-slow-128x64-4s", 128, 64, snapshot.CategoryGrayscaleSlow, 4 * time.Second},
		{"grayscale-slow-320x240-4s", 320, 240, snapshot.CategoryGrayscaleSlow, 4 * time.Second},
		{"mono-fast-8x16-4s", 8, 16, snapshot.CategoryMono, 4 * time.Second},
		{"mono-fast-128x32-4s", 128, 32, snapshot.CategoryMono, 4 * time.Second},
		{"mono-fast-128x64-initial", 128, 64, snapshot.CategoryMono, time.Millisecond},
		{"mono-fast-128x64-4s", 128, 64, snapshot.CategoryMono, 4 * time.Second},
		{"mono-slow-200x200-initial", 200, 200, snapshot.CategoryMonoSlow, time.Millisecond},
		{"mono-slow-200x200-4s", 200, 200, snapshot.CategoryMonoSlow, 4 * time.Second},
		{"mono-slow-250x122-4s", 250, 122, snapshot.CategoryMonoSlow, 4 * time.Second},
		{"color-slow-200x200-initial", 200, 200, snapshot.CategoryColorSlow, time.Millisecond},
		{"color-slow-200x200-4s", 200, 200, snapshot.CategoryColorSlow, 4 * time.Second},
	} {
		t.Run(sample.name, func(t *testing.T) {
			path := snapshot.RenderSnapshot(t,
				snapshot.WithMode("attract_cube"),
				snapshot.WithDimensions(sample.w, sample.h),
				snapshot.WithDisplayCategory(sample.category),
				snapshot.WithOutputDir(outputDir),
				snapshot.WithBasename(sample.name),
				snapshot.WithFrameInterval(sample.interval),
				snapshot.WithFrameCount(momentFrames),
			)
			snapshot.VerifyAll(t, path, sample.w, sample.h)
			if sample.category == snapshot.CategoryMono || sample.category == snapshot.CategoryMonoSlow {
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				img, err := png.Decode(f)
				if closeErr := f.Close(); closeErr != nil {
					t.Fatal(closeErr)
				}
				if err != nil {
					t.Fatal(err)
				}
				white := 0
				for y := 0; y < sample.h; y++ {
					for x := 0; x < sample.w; x++ {
						r, g, b, _ := img.At(x, y).RGBA()
						if r != g || g != b || (r != 0 && r != 0xffff) {
							t.Fatalf("snapshot contains non-binary pixel at (%d,%d)", x, y)
						}
						if r == 0xffff {
							white++
						}
					}
				}
				if white == 0 || white >= sample.w*sample.h/2 {
					t.Fatalf("snapshot has %d white pixels, not a wireframe", white)
				}
			}
			paths = append(paths, path)
		})
	}
	slowInitial, err := os.ReadFile(filepath.Join(outputDir, "grayscale-slow-128x64-initial_0001.png"))
	if err != nil {
		t.Fatal(err)
	}
	slowLater, err := os.ReadFile(filepath.Join(outputDir, "grayscale-slow-128x64-4s_0001.png"))
	if err != nil {
		t.Fatal(err)
	}
	fastLater, err := os.ReadFile(filepath.Join(outputDir, "grayscale-fast-128x64-4s_0001.png"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(slowInitial, slowLater) {
		t.Fatal("grayscale slow panel changed over time; it should hold one still")
	}
	if bytes.Equal(slowLater, fastLater) {
		t.Fatal("grayscale fast panel at 4s matches the slow still; it should animate")
	}
	for _, names := range [][2]string{
		{"mono-fast-128x64-initial", "mono-fast-128x64-4s"},
		{"mono-slow-200x200-initial", "mono-slow-200x200-4s"},
		{"color-slow-200x200-initial", "color-slow-200x200-4s"},
	} {
		first, err := os.ReadFile(filepath.Join(outputDir, names[0]+"_0001.png"))
		if err != nil {
			t.Fatal(err)
		}
		second, err := os.ReadFile(filepath.Join(outputDir, names[1]+"_0001.png"))
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(first, second) != (names[0] != "mono-fast-128x64-initial") {
			t.Fatalf("snapshot timing incorrect for %s", names[0])
		}
	}
	paths = appendMatrixSnapshots(t, outputDir, paths)
	if err := snapshot.WriteGalleryFragmentFromPaths(outputDir, "attract_cube", paths); err != nil {
		t.Fatal(err)
	}
	keep := map[string]bool{}
	for _, p := range paths {
		keep[filepath.Base(p)] = true
	}
	snapshot.Prune(t, outputDir, "_0001.png", keep)
}

// cubeGIFStyles are the fast-refresh classes the rotating cube is recorded on.
var cubeGIFStyles = []snapshot.GIFStyle{
	{Name: "color-fast-240x240", Width: 240, Height: 240},
	{Name: "grayscale-fast-240x240", Width: 240, Height: 240},
	{Name: "mono-fast-128x64", Width: 128, Height: 64},
}

// TestSnapshotsGIF records the rotating cube on each fast-refresh class.
// Four seconds covers the cube's slow tumble; the PNG test samples moments up
// to 8s for the same reason.
func TestSnapshotsGIF(t *testing.T) {
	t.Cleanup(func() {
		if err := attract_cube.SetPolicy(attract_cube.DefaultPolicy()); err != nil {
			t.Error(err)
		}
	})
	dir := snapshot.OutputDir(t, snapshot.DefaultDir)
	keep := map[string]bool{}
	for _, s := range cubeGIFStyles {
		keep[s.Name+".gif"] = true
	}
	defer snapshot.Prune(t, dir, ".gif", keep)
	snapshot.RenderGIFSet(t, "attract_cube", dir,
		cubeGIFStyles,
		snapshot.WithFrameCount(int(4*time.Second/snapshot.DefaultGIFInterval)),
		snapshot.WithPreRender(func() {
			if err := attract_cube.SetPolicy(attract_cube.DefaultPolicy()); err != nil {
				t.Fatal(err)
			}
		}),
	)
}
