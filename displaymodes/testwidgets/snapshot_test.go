package testwidgets

import (
	"fmt"
	"image"
	"path/filepath"
	"sort"
	"testing"
	"time"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// gifDuration is how long each animated entry's GIF runs.
const gifDuration = 4 * time.Second

// panelSize is one panel surface a widget is rendered on.
type panelSize struct {
	class  string // capability class, e.g. "color-fast"
	width  int
	height int
}

func (p panelSize) name() string { return fmt.Sprintf("%s-%dx%d", p.class, p.width, p.height) }

func (p panelSize) category() snapshot.DisplayCategory {
	return snapshot.CategoryForName(p.class + "-")
}

func (p panelSize) fast() bool {
	return p.class == "mono-fast" || p.class == "grayscale-fast" || p.class == "color-fast"
}

// capabilityClass maps a driver's declared capability to its style class name.
func capabilityClass(capability panelcap.Capability) string {
	switch capability {
	case panelcap.MonoSlow:
		return "mono-slow"
	case panelcap.MonoFast:
		return "mono-fast"
	case panelcap.GrayscaleSlow:
		return "grayscale-slow"
	case panelcap.GrayscaleFast:
		return "grayscale-fast"
	case panelcap.ColorSlow:
		return "color-slow"
	default:
		return "color-fast"
	}
}

// panelSizes returns every distinct surface the registered panels present:
// each screen's dimensions and driver capability, in both orientations.
func panelSizes(t *testing.T) []panelSize {
	t.Helper()
	seen := map[panelSize]bool{}
	for _, p := range panels.All() {
		for _, g := range p.Geometries() {
			w, h := g.Size.X, g.Size.Y
			if !g.Capability.Valid() || w <= 0 || h <= 0 {
				continue // no registered driver, or no size
			}
			class := capabilityClass(g.Capability)
			seen[panelSize{class, w, h}] = true
			seen[panelSize{class, h, w}] = true
		}
	}
	if len(seen) == 0 {
		t.Fatal("no panel sizes found in the panel registry")
	}

	out := make([]panelSize, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name() < out[j].name() })
	return out
}

// pinEntry returns snapshot options that render only the named entry.
func pinEntry(name string) []snapshot.SnapshotOption {
	return []snapshot.SnapshotOption{
		snapshot.WithReset(func() { pinned = "" }),
		snapshot.WithPreRender(func() { pinned = name }),
	}
}

// skipIfUnrenderable skips a subtest when the entry's widget draws nothing at
// size, e.g. a borderframe on a panel under its 16x16 minimum, or a shimmer
// whose motes never land on a panel a few pixels across. An animated entry is
// stepped through its GIF's span before it counts as drawing nothing.
func skipIfUnrenderable(t *testing.T, e entry, size panelSize) {
	t.Helper()
	mono := size.class == "mono-slow" || size.class == "mono-fast"
	d := e.build(demoEnv{size: image.Pt(size.width, size.height), face: font.Default(), mono: mono})
	frames := 1
	if e.animated {
		frames = int(gifDuration/snapshot.DefaultGIFInterval) + 1
	}
	for i := 0; i < frames; i++ {
		step := time.Duration(0)
		if i > 0 {
			step = snapshot.DefaultGIFInterval
		}
		if s := d(step); s != nil && hasInk(s.Image) {
			return
		}
	}
	t.Skipf("%s draws nothing at %dx%d", e.name(), size.width, size.height)
}

// hasInk reports whether any pixel of img is not fully transparent.
func hasInk(img image.Image) bool {
	if img == nil {
		return false
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return true
			}
		}
	}
	return false
}

// settleFrames is how many passes a PNG capture renders so an animated entry
// is shown mid-animation rather than at its first frame.
func settleFrames(e entry) int {
	n := int(e.settle/snapshot.DefaultFrameInterval) + 1
	if n > snapshot.MaxFrameCount {
		n = snapshot.MaxFrameCount
	}
	return n
}

// TestSnapshotsPNG renders every showcase entry on every panel surface, named
// <widget>-<variant>-<class>-<W>x<H>. An entry that draws nothing on a
// surface is skipped, so the runner's every-style contract does not fit and
// this renders with RenderSnapshot directly.
func TestSnapshotsPNG(t *testing.T) {
	t.Cleanup(func() { pinned = "" })
	dir := snapshot.OutputDir(t, snapshot.DefaultDir)

	sizes := panelSizes(t)
	var pngPaths []string
	keep := map[string]bool{}
	for _, e := range showcase() {
		e := e
		for _, size := range sizes {
			size := size
			name := e.name() + "-" + size.name()
			t.Run(name, func(t *testing.T) {
				skipIfUnrenderable(t, e, size)
				opts := append([]snapshot.SnapshotOption{
					snapshot.WithMode("testwidgets"),
					snapshot.WithDimensions(size.width, size.height),
					snapshot.WithDisplayCategory(size.category()),
					snapshot.WithOutputDir(dir),
					snapshot.WithBasename(name),
					snapshot.WithFrameCount(settleFrames(e)),
				}, pinEntry(e.name())...)
				pngPath := snapshot.RenderSnapshot(t, opts...)
				snapshot.VerifyPNG(t, pngPath)
				snapshot.VerifyDimensions(t, pngPath, size.width, size.height)
				pngPaths = append(pngPaths, pngPath)
				keep[filepath.Base(pngPath)] = true
			})
		}
	}

	if err := snapshot.WriteGalleryFragmentFromPaths(dir, "testwidgets", pngPaths); err != nil {
		t.Fatalf("failed to write gallery fragment: %v", err)
	}
	snapshot.Prune(t, dir, "_0001.png", keep)
}

// TestSnapshotsGIF records a GIF of every animated entry on every
// fast-refresh panel surface.
func TestSnapshotsGIF(t *testing.T) {
	t.Cleanup(func() { pinned = "" })
	dir := snapshot.OutputDir(t, snapshot.DefaultDir)
	keep := map[string]bool{}

	frames := int(gifDuration / snapshot.DefaultGIFInterval)
	for _, e := range showcase() {
		if !e.animated {
			continue
		}
		e := e
		for _, size := range panelSizes(t) {
			if !size.fast() {
				continue
			}
			size := size
			name := e.name() + "-" + size.name()
			t.Run(name, func(t *testing.T) {
				skipIfUnrenderable(t, e, size)
				opts := append([]snapshot.SnapshotOption{
					snapshot.WithMode("testwidgets"),
					snapshot.WithDimensions(size.width, size.height),
					snapshot.WithDisplayCategory(size.category()),
					snapshot.WithOutputDir(dir),
					snapshot.WithBasename(name),
					snapshot.WithFrameCount(frames),
					snapshot.WithFrameInterval(snapshot.DefaultGIFInterval),
				}, pinEntry(e.name())...)
				res := snapshot.RenderAnimation(t, opts...)
				snapshot.VerifyAnimation(t, res, size.width, size.height)
				keep[filepath.Base(res.Path)] = true
			})
		}
	}
	snapshot.Prune(t, dir, ".gif", keep)
}
