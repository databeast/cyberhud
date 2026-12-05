package attract_geometric

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

var snapshotOutputDir = filepath.Join("snapshots")

func categoryFromStyleName(name string) testsnapshot.DisplayCategory {
	switch {
	case strings.HasPrefix(name, "color-slow-"):
		return testsnapshot.CategoryColorSlow
	case strings.HasPrefix(name, "color-"):
		return testsnapshot.CategoryColor
	case strings.HasPrefix(name, "mono-slow-"):
		return testsnapshot.CategoryEink
	case strings.HasPrefix(name, "mono-"):
		return testsnapshot.CategoryMono
	case strings.HasPrefix(name, "grayscale-slow-"):
		return testsnapshot.CategoryGrayscaleSlow
	case strings.HasPrefix(name, "grayscale-fast-"):
		return testsnapshot.CategoryGrayscale
	default:
		return testsnapshot.CategoryColor
	}
}

func TestGeometricPNGSnapshots(t *testing.T) {
	t.Cleanup(func() { SetPolicy(DefaultPolicy()) })

	styles := SnapshotStyles()
	if len(styles) == 0 {
		t.Fatal("geometric registry contains zero styles")
	}

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	var pngPaths []string
	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			// Fast panels start empty and fade their clusters in, so run the
			// animation as long as the GIFs do (3s) and capture the last
			// frame. Slow panels render their settled frame immediately.
			frameCount := int(3 * time.Second / testsnapshot.DefaultGIFInterval)
			if !reqs.Capability.Fast() {
				frameCount = 1
			}

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("attract_geometric"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(categoryFromStyleName(s.Name())),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithFrameCount(frameCount),
				testsnapshot.WithFrameInterval(testsnapshot.DefaultGIFInterval),
				testsnapshot.WithPreRender(func() {
					SetPolicy(DefaultPolicy())
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
			pngPaths = append(pngPaths, pngPath)
		})
	}

	if err := testsnapshot.WriteGalleryFragmentFromPaths(snapshotOutputDir, "attract_geometric", pngPaths); err != nil {
		t.Fatalf("failed to write gallery fragment: %v", err)
	}
}

// TestGeometricGIFSnapshots records an animated GIF per standard animated style
// into snapshots/, next to the PNGs. It is declared after the PNG test, which
// clears snapshots/ first, so the GIFs survive a full run.
func TestGeometricGIFSnapshots(t *testing.T) {
	testsnapshot.RenderGIFSet(t, "attract_geometric", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(SnapshotStyles(), testsnapshot.StandardGIFStyles...),
		testsnapshot.WithPreRender(func() { SetPolicy(DefaultPolicy()) }),
	)
}
