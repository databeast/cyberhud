package testwidgets

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

var snapshotOutputDir = filepath.Join("snapshots")

// gifDuration is how long each animated entry's GIF runs.
const gifDuration = 4 * time.Second

// panelSize is one panel surface a widget is rendered on.
type panelSize struct {
	class  string // capability class, e.g. "color-fast"
	width  int
	height int
}

func (p panelSize) name() string { return fmt.Sprintf("%s-%dx%d", p.class, p.width, p.height) }

func (p panelSize) category() testsnapshot.DisplayCategory {
	switch p.class {
	case "mono-slow":
		return testsnapshot.CategoryEink
	case "mono-fast":
		return testsnapshot.CategoryMono
	case "grayscale-slow":
		return testsnapshot.CategoryGrayscaleSlow
	case "grayscale-fast":
		return testsnapshot.CategoryGrayscale
	case "color-slow":
		return testsnapshot.CategoryColorSlow
	default:
		return testsnapshot.CategoryColor
	}
}

func (p panelSize) fast() bool {
	return p.class == "mono-fast" || p.class == "grayscale-fast" || p.class == "color-fast"
}

// capabilityClass maps a driver's declared capability to its style class name.
func capabilityClass(capability int) string {
	switch capability {
	case textlayout.CapMonoSlow:
		return "mono-slow"
	case textlayout.CapMonoFast:
		return "mono-fast"
	case textlayout.CapGrayscaleSlow:
		return "grayscale-slow"
	case textlayout.CapGrayscaleFast:
		return "grayscale-fast"
	case textlayout.CapColorSlow:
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
	add := func(controller string, w, h int) {
		def, ok := driver.Get(controller)
		if !ok || w <= 0 || h <= 0 {
			return
		}
		class := capabilityClass(def.Capability)
		seen[panelSize{class, w, h}] = true
		seen[panelSize{class, h, w}] = true
	}
	for _, p := range panels.All() {
		add(p.Controller, p.Config.Width, p.Config.Height)
		for _, s := range p.Virtual {
			add(s.Controller, s.Config.Width, s.Config.Height)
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
func pinEntry(name string) []testsnapshot.SnapshotOption {
	return []testsnapshot.SnapshotOption{
		testsnapshot.WithReset(func() { pinned = "" }),
		testsnapshot.WithPreRender(func() { pinned = name }),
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
		frames = int(gifDuration/testsnapshot.DefaultGIFInterval) + 1
	}
	for i := 0; i < frames; i++ {
		step := time.Duration(0)
		if i > 0 {
			step = testsnapshot.DefaultGIFInterval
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
	n := int(e.settle/testsnapshot.DefaultFrameInterval) + 1
	if n > testsnapshot.MaxFrameCount {
		n = testsnapshot.MaxFrameCount
	}
	return n
}

// TestTestWidgetsPNGSnapshots renders every showcase entry on every panel
// surface, named <widget>-<variant>-<class>-<W>x<H>.
func TestTestWidgetsPNGSnapshots(t *testing.T) {
	t.Cleanup(func() { pinned = "" })

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	sizes := panelSizes(t)
	var pngPaths []string
	for _, e := range showcase() {
		e := e
		for _, size := range sizes {
			size := size
			name := e.name() + "-" + size.name()
			t.Run(name, func(t *testing.T) {
				skipIfUnrenderable(t, e, size)
				opts := append([]testsnapshot.SnapshotOption{
					testsnapshot.WithMode("testwidgets"),
					testsnapshot.WithDimensions(size.width, size.height),
					testsnapshot.WithDisplayCategory(size.category()),
					testsnapshot.WithOutputDir(snapshotOutputDir),
					testsnapshot.WithBasename(name),
					testsnapshot.WithFrameCount(settleFrames(e)),
				}, pinEntry(e.name())...)
				pngPath := testsnapshot.RenderSnapshot(t, opts...)
				testsnapshot.VerifyPNG(t, pngPath)
				testsnapshot.VerifyDimensions(t, pngPath, size.width, size.height)
				pngPaths = append(pngPaths, pngPath)
			})
		}
	}

	if err := testsnapshot.WriteGalleryFragmentFromPaths(snapshotOutputDir, "testwidgets", pngPaths); err != nil {
		t.Fatalf("failed to write gallery fragment: %v", err)
	}
}

// TestTestWidgetsGIFSnapshots records a GIF of every animated entry on every
// fast-refresh panel surface. It runs after the PNG test, which clears the
// snapshot directory.
func TestTestWidgetsGIFSnapshots(t *testing.T) {
	t.Cleanup(func() { pinned = "" })
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	frames := int(gifDuration / testsnapshot.DefaultGIFInterval)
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
				opts := append([]testsnapshot.SnapshotOption{
					testsnapshot.WithMode("testwidgets"),
					testsnapshot.WithDimensions(size.width, size.height),
					testsnapshot.WithDisplayCategory(size.category()),
					testsnapshot.WithOutputDir(snapshotOutputDir),
					testsnapshot.WithBasename(name),
					testsnapshot.WithFrameCount(frames),
					testsnapshot.WithFrameInterval(testsnapshot.DefaultGIFInterval),
				}, pinEntry(e.name())...)
				res := testsnapshot.RenderAnimation(t, opts...)
				testsnapshot.VerifyAnimation(t, res, size.width, size.height)
			})
		}
	}
}
