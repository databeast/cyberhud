package testsnapshot

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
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

// namedStyle is the part of style.Style a GIF selection needs, so styles from
// any mode's registry can be passed regardless of its snapshot and policy types.
type namedStyle interface {
	Name() string
	Requirements() style.SurfaceRequirements
}

// SelectGIFStyles returns the registered styles whose names appear in names,
// in the order of names, each at its own minimum dimensions. Names a mode does
// not register are skipped, so a mode can pass StandardGIFStyles and receive
// whichever of them it has.
func SelectGIFStyles[S namedStyle](registered []S, names ...string) []GIFStyle {
	byName := make(map[string]S, len(registered))
	for _, s := range registered {
		byName[s.Name()] = s
	}
	var out []GIFStyle
	for _, n := range names {
		s, ok := byName[n]
		if !ok {
			continue
		}
		reqs := s.Requirements()
		if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
			continue
		}
		out = append(out, GIFStyle{Name: n, Width: reqs.MinWidth, Height: reqs.MinHeight})
	}
	return out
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
	if len(styles) == 0 {
		t.Fatalf("snapshottest: no GIF styles selected for mode %q", mode)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("snapshottest: cannot create output directory %q: %v", outputDir, err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name, func(t *testing.T) {
			category, ok := fastCategory(s.Name)
			if !ok {
				t.Fatalf("snapshottest: %q is not a fast-refresh style; slow styles are not animated", s.Name)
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
