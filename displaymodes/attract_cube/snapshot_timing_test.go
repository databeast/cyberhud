package attract_cube

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/databeast/cyberhud/internal/snapshot"
)

// stillAt renders the cube on a panel of the given class and size, interval
// into its tumble, and returns the PNG's bytes.
func stillAt(t *testing.T, name string, w, h int, category snapshot.DisplayCategory, interval time.Duration) []byte {
	t.Helper()
	path := snapshot.RenderSnapshot(t,
		snapshot.WithMode("attract_cube"),
		snapshot.WithDimensions(w, h),
		snapshot.WithDisplayCategory(category),
		snapshot.WithOutputDir(t.TempDir()),
		snapshot.WithBasename(name),
		snapshot.WithFrameInterval(interval),
		snapshot.WithFrameCount(momentFrames),
		snapshot.WithReset(defaultPolicy),
	)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestSlowPanelsHoldOneStill checks what each panel class shows over time: a
// slow-refresh panel holds one still, a fast one animates.
func TestSlowPanelsHoldOneStill(t *testing.T) {
	for _, panel := range []struct {
		name     string
		w, h     int
		category snapshot.DisplayCategory
		holds    bool
	}{
		{"grayscale-slow-128x64", 128, 64, snapshot.CategoryGrayscaleSlow, true},
		{"mono-slow-200x200", 200, 200, snapshot.CategoryMonoSlow, true},
		{"color-slow-200x200", 200, 200, snapshot.CategoryColorSlow, true},
		{"grayscale-fast-128x64", 128, 64, snapshot.CategoryGrayscale, false},
		{"mono-fast-128x64", 128, 64, snapshot.CategoryMono, false},
	} {
		t.Run(panel.name, func(t *testing.T) {
			first := stillAt(t, panel.name+"-initial", panel.w, panel.h, panel.category, time.Millisecond)
			later := stillAt(t, panel.name+"-later", panel.w, panel.h, panel.category, momentInterval)
			if got := bytes.Equal(first, later); got != panel.holds {
				t.Fatalf("still unchanged over time = %t, want %t", got, panel.holds)
			}
		})
	}
}
