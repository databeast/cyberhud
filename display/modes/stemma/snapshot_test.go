package stemma_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// snapshotOutputDir is the persistent directory where stemma snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

// categoryFromStyleName derives the testsnapshot.DisplayCategory from a
// style's capability prefix, so each style is rendered on the kind of panel it
// is declared for.
func categoryFromStyleName(name string) testsnapshot.DisplayCategory {
	switch {
	case strings.HasPrefix(name, "mono-"):
		return testsnapshot.CategoryMono
	case strings.HasPrefix(name, "grayscale-slow-"):
		return testsnapshot.CategoryGrayscaleSlow
	case strings.HasPrefix(name, "grayscale-fast-"):
		return testsnapshot.CategoryGrayscale
	case strings.HasPrefix(name, "color-slow-"):
		return testsnapshot.CategoryColorSlow
	default:
		return testsnapshot.CategoryColor
	}
}

// TestStemmaPNGSnapshots enumerates all registered stemma styles and generates
// a snapshot PNG for each through the full production pipeline via the
// testsnapshot framework.
//
// Each style is rendered at its own declared resolution and on a panel of its
// own capability (1-bit, grayscale or color), fed by a test scanner holding a
// fixed set of devices, so the PNG shows what that panel shows.
func TestStemmaPNGSnapshots(t *testing.T) {
	styles := stemma.StemmaRegistryEnumerate()
	if len(styles) < 116 {
		t.Fatalf("expected 116+ stemma styles, got %d", len(styles))
	}

	// Ensure the output directory exists and is clean.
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

			// Build a policy that targets the current style.
			p := stemma.DefaultPolicy()
			p.Style = s.Name()
			scanner := source.NewTestScanner(
				&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C, Name: "SSD1306 OLED display (128x64)", Present: true},
				&source.Device{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
				&source.Device{Bus: "/dev/i2c-3", Addr: 0x44, Name: "SHT30/SHT31 humidity sensor", Present: false},
				&source.Device{Bus: "/dev/i2c-3", Addr: 0x29, Name: "TSL2591 light sensor", Present: true},
				&source.Device{Bus: "/dev/i2c-6", Addr: 0x68, Name: "MPU6050 motion sensor", Present: true},
			)
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithMode("stemma"),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithDisplayCategory(categoryFromStyleName(s.Name())),
				testsnapshot.WithScanner(scanner),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithPreRender(func() {
					stemma.SetPolicy(p)
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, reqs.MinWidth, reqs.MinHeight)
		})
	}
}
