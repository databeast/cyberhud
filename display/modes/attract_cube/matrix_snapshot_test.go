package attract_cube_test

import (
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_cube"
	"github.com/databeast/cyberhud/internal/snapshot"
)

func appendMatrixSnapshots(t *testing.T, outputDir string, paths []string) []string {
	t.Helper()
	for _, s := range attract_cube.SnapshotStyles() {
		req := s.Requirements()
		category := snapshot.CategoryFor(req.Capability)
		t.Run(s.ID().Name(), func(t *testing.T) {
			path := snapshot.RenderSnapshot(t,
				snapshot.WithMode("attract_cube"),
				snapshot.WithDimensions(req.MinWidth, req.MinHeight),
				snapshot.WithDisplayCategory(category),
				snapshot.WithOutputDir(outputDir),
				snapshot.WithBasename(s.ID().Name()),
				snapshot.WithFrameInterval(4*time.Second),
				snapshot.WithFrameCount(momentFrames),
				snapshot.WithPreRender(func() {
					if err := attract_cube.SetPolicy(attract_cube.DefaultPolicy()); err != nil {
						t.Fatal(err)
					}
				}),
			)
			snapshot.VerifyAll(t, path, req.MinWidth, req.MinHeight)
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
			bg := img.At(0, 0)
			different := 0
			for y := 0; y < req.MinHeight; y++ {
				for x := 0; x < req.MinWidth; x++ {
					if img.At(x, y) != bg {
						different++
					}
				}
			}
			if different < 2 {
				t.Fatalf("cube has only %d non-background pixels", different)
			}
			paths = append(paths, path)
		})
	}
	return paths
}
