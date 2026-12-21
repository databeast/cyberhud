package snapshot

import (
	"os"
	"strings"
	"testing"
	"time"
)

// StandardGIFStyles is the default sample of styles worth animating: one per
// capability class that refreshes fast enough to animate, at a common mid-size
// panel, plus the ultra-low-res size where many modes switch to a dedicated
// layout. Slow-refresh styles show one frozen frame and are never animated.
var StandardGIFStyles = []string{
	"color-fast-240x240",
	"grayscale-fast-240x240",
	"mono-fast-128x64",
	"color-fast-16x8",
}

// Default GIF capture length: three seconds at the hardware's 30fps tick.
const (
	DefaultGIFInterval = DefaultFrameInterval
	DefaultGIFDuration = 3 * time.Second
)

// GIFStyle names a style to animate and the panel size it renders at.
type GIFStyle struct {
	Name   string
	Width  int
	Height int
}

// fastCategory maps a fast-refresh style name to its display category.
func fastCategory(name string) (DisplayCategory, bool) {
	switch {
	case strings.HasPrefix(name, "color-fast-"):
		return CategoryColor, true
	case strings.HasPrefix(name, "grayscale-fast-"):
		return CategoryGrayscale, true
	case strings.HasPrefix(name, "mono-fast-"):
		return CategoryMono, true
	}
	return 0, false
}

// RenderGIFSet records one animated GIF per style into outputDir, named
// <style>.gif, and verifies each. Every style runs as its own subtest.
//
// Captures default to DefaultGIFDuration at DefaultGIFInterval. opts are
// applied after the defaults, so a mode can lengthen its capture with
// WithFrameCount/WithFrameInterval, and supply its policy and data setup with
// WithReset/WithPreRender.
//
// Only fast-refresh styles are accepted: a slow-refresh style shows one frozen
// frame, and a GIF of it would only repeat the PNG.
func RenderGIFSet(t *testing.T, mode, outputDir string, styles []GIFStyle, opts ...SnapshotOption) {
	t.Helper()
	skipUnderRace(t)
	if len(styles) == 0 {
		t.Fatalf("snapshot: no GIF styles selected for mode %q", mode)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("snapshot: cannot create output directory %q: %v", outputDir, err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name, func(t *testing.T) {
			category, ok := fastCategory(s.Name)
			if !ok {
				t.Fatalf("snapshot: %q is not a fast-refresh style; slow styles are not animated", s.Name)
			}
			all := append([]SnapshotOption{
				WithMode(mode),
				WithDimensions(s.Width, s.Height),
				WithDisplayCategory(category),
				WithOutputDir(outputDir),
				WithBasename(s.Name),
				WithFrameCount(int(DefaultGIFDuration / DefaultGIFInterval)),
				WithFrameInterval(DefaultGIFInterval),
			}, opts...)

			res := RenderAnimation(t, all...)
			VerifyAnimation(t, res, s.Width, s.Height)
			t.Logf("%s: %d frames, %d quantized to the GIF palette", res.Path, res.Frames, res.LossyFrames)
		})
	}
}
