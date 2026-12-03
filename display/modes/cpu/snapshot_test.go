package cpu_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modes/cpu"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

// snapshotOutputDir is the directory where cpu snapshot PNGs are written.
var snapshotOutputDir = filepath.Join("snapshots")

func categoryFromStyle(name string) testsnapshot.DisplayCategory {
	switch {
	case strings.HasPrefix(name, "grayscale-"):
		return testsnapshot.CategoryGrayscale
	case strings.HasPrefix(name, "mono-slow-"):
		return testsnapshot.CategoryEink
	case strings.HasPrefix(name, "mono-"):
		return testsnapshot.CategoryMono
	default:
		return testsnapshot.CategoryColor
	}
}

// TestCPUPNGSnapshots renders one deterministic PNG per registered style at
// the panel resolution the style declares.
func TestCPUPNGSnapshots(t *testing.T) {
	styles := cpu.RegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("cpu registry contains zero styles")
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
			width, height := reqs.MinWidth, reqs.MinHeight
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("cpu"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(categoryFromStyle(s.Name())),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() { cpu.SetPolicy(cpu.DefaultPolicy()) }),
				testsnapshot.WithPreRender(func() {
					cpu.SetPolicy(cpu.Policy{Style: s.Name(), Font: "auto"})
					cpu.SetSamplerForTest(cpu.NewFakeSampler())
				}),
			)
			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}
