package attract_matrix

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
)

// snapshotOutputDir is the persistent directory where matrix snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// categoryFromStyleName derives the testsnapshot.DisplayCategory from a matrix
// style's name prefix.
func categoryFromStyleName(name string) testsnapshot.DisplayCategory {
	switch {
	case strings.HasPrefix(name, "color-slow-"):
		return testsnapshot.CategoryColor
	case strings.HasPrefix(name, "color-"):
		return testsnapshot.CategoryColor
	case strings.HasPrefix(name, "mono-slow-"):
		return testsnapshot.CategoryEink
	case strings.HasPrefix(name, "mono-"):
		return testsnapshot.CategoryMono
	case strings.HasPrefix(name, "grayscale-slow-"):
		return testsnapshot.CategoryGrayscale
	case strings.HasPrefix(name, "grayscale-fast-"):
		return testsnapshot.CategoryGrayscale
	default:
		return testsnapshot.CategoryColor
	}
}

// cyclePeak is the midpoint of the 45s rain intensity cycle, where the
// "CYBERHUD" splash shows.
const cyclePeak = 22500 * time.Millisecond

// cyclePeakInterval returns the frame interval that lands the last of frames
// renders on the cycle peak. The cycle starts on the first frame, so the last
// frame is frames-1 intervals later. The rain itself caps each step at its
// stall limit, so the columns advance a normal few frames' worth.
func cyclePeakInterval(frames int) time.Duration {
	if frames < 2 {
		return testsnapshot.DefaultFrameInterval
	}
	return cyclePeak / time.Duration(frames-1)
}

// TestMatrixPNGSnapshots enumerates all registered matrix styles and renders each
// through the full production pipeline via the snapshottest framework.
func TestMatrixPNGSnapshots(t *testing.T) {
	styles := SnapshotStyles()
	if len(styles) == 0 {
		t.Fatal("matrixRegistry contains zero styles")
	}

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
				t.Skip("skipping: style has unconstrained dimensions")
			}

			category := categoryFromStyleName(s.Name())

			frameCount := 7
			if reqs.Capability == style.MonoSlow || reqs.Capability == style.GrayscaleSlow || reqs.Capability == style.ColorSlow {
				frameCount = 1
			}

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("attract_matrix"),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithFrameCount(frameCount),
				testsnapshot.WithFrameInterval(cyclePeakInterval(frameCount)),
				testsnapshot.WithReset(ResetDerivedCaches),
				testsnapshot.WithPreRender(func() {
					SetPolicy(DefaultPolicy())
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// TestMatrixShowcaseSnapshots produces a comprehensive matrix of PNG images
// combining policy variations with panel resolutions.
func TestMatrixShowcaseSnapshots(t *testing.T) {
	outputDir := filepath.Join("snapshots", "showcase")

	if err := os.RemoveAll(outputDir); err != nil {
		t.Fatalf("failed to clean showcase output directory: %v", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("failed to create showcase output directory: %v", err)
	}

	type policyConfig struct {
		name   string
		policy Policy
	}

	policies := []policyConfig{
		{"default", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 16, Density: 1.0, ShowBackground: false}},
		{"sparse", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 8, Density: 0.3, ShowBackground: false}},
		{"background", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 16, Density: 1.0, ShowBackground: true}},
		{"short-trails", Policy{MinSpeed: 3, MaxSpeed: 12, TrailLength: 4, Density: 1.0, ShowBackground: false}},
	}

	type panelSpec struct {
		name     string
		width    int
		height   int
		category testsnapshot.DisplayCategory
	}

	panels := []panelSpec{
		{"240x135_color", 240, 135, testsnapshot.CategoryColor},
		{"320x240_color", 320, 240, testsnapshot.CategoryColor},
		{"128x64_mono", 128, 64, testsnapshot.CategoryMono},
		{"296x128_eink", 296, 128, testsnapshot.CategoryEink},
	}

	for _, pc := range policies {
		for _, pan := range panels {
			pc := pc
			pan := pan
			name := pan.name + "_" + pc.name
			t.Run(name, func(t *testing.T) {
				frameCount := 7
				if pan.category == testsnapshot.CategoryEink {
					frameCount = 1
				}

				pngPath := testsnapshot.RenderSnapshot(t,
					testsnapshot.WithMode("attract_matrix"),
					testsnapshot.WithDimensions(pan.width, pan.height),
					testsnapshot.WithDisplayCategory(pan.category),
					testsnapshot.WithOutputDir(outputDir),
					testsnapshot.WithBasename(name),
					testsnapshot.WithFrameCount(frameCount),
					testsnapshot.WithFrameInterval(cyclePeakInterval(frameCount)),
					testsnapshot.WithReset(ResetDerivedCaches),
					testsnapshot.WithPreRender(func() {
						SetPolicy(pc.policy)
					}),
				)

				testsnapshot.VerifyAll(t, pngPath, pan.width, pan.height)
			})
		}
	}
}

// TestMatrixGIFSnapshots records an animated GIF per standard animated style
// into snapshots/, next to the PNGs. It is declared after the PNG test, which
// clears snapshots/ first, so the GIFs survive a full run.
func TestMatrixGIFSnapshots(t *testing.T) {
	testsnapshot.RenderGIFSet(t, "attract_matrix", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(SnapshotStyles(), testsnapshot.StandardGIFStyles...),
		testsnapshot.WithReset(ResetDerivedCaches),
		// The rain is slow to build; five seconds shows columns falling the full panel.
		testsnapshot.WithFrameCount(int(5 * time.Second / testsnapshot.DefaultGIFInterval)),
		testsnapshot.WithPreRender(func() { SetPolicy(DefaultPolicy()) }),
	)
}
