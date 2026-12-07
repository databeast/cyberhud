package region

import (
	"errors"
	"image"
	"image/color"
	"image/draw"
	"io"
	"log"
	"sync"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// quietLogs silences the package's log output for the duration of a test.
func quietLogs(t *testing.T) {
	t.Helper()
	prev := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(prev) })
}

// fakeTarget is a driver.DrawTarget that keeps a copy of every frame it is given.
type fakeTarget struct {
	mu     sync.Mutex
	bounds image.Rectangle
	frames []*image.RGBA
	err    error
	order  *[]string // optional shared log of which target drew, in call order
	name   string
}

func (f *fakeTarget) Bounds() image.Rectangle { return f.bounds }

func (f *fakeTarget) DrawImage(img draw.Image) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	b := img.Bounds()
	cp := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(cp, cp.Bounds(), img, b.Min, draw.Src)
	f.frames = append(f.frames, cp)
	if f.order != nil {
		*f.order = append(*f.order, f.name)
	}
	return f.err
}

func (f *fakeTarget) last(t *testing.T) *image.RGBA {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.frames) == 0 {
		t.Fatalf("target %q received no frames", f.name)
	}
	return f.frames[len(f.frames)-1]
}

func (f *fakeTarget) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.frames)
}

var errTarget = errors.New("target failure")

// stubInstance is a ModeInstance that records its lifecycle.
type stubInstance struct {
	id            string
	log           *[]string
	activateFn    func()
	deactivateFn  func()
	activated     int
	deactivated   int
	hintsAtActive textlayout.TextHints
	hints         textlayout.TextHints
	gotHints      bool
}

func (s *stubInstance) ID() string { return s.id }
func (s *stubInstance) Activate() {
	s.activated++
	s.hintsAtActive = s.hints
	s.record("activate:" + s.id)
	if s.activateFn != nil {
		s.activateFn()
	}
}
func (s *stubInstance) Deactivate() {
	s.deactivated++
	s.record("deactivate:" + s.id)
	if s.deactivateFn != nil {
		s.deactivateFn()
	}
}
func (s *stubInstance) ActionHandler() action.Handler { return nil }
func (s *stubInstance) BuildView() style.ViewData     { return style.ViewData{} }
func (s *stubInstance) RenderCacheKey() uint32        { return 0 }
func (s *stubInstance) record(ev string) {
	if s.log != nil {
		*s.log = append(*s.log, ev)
	}
}

// hintedInstance additionally implements HintsReceiver.
type hintedInstance struct{ stubInstance }

func (h *hintedInstance) SetPanelHints(hints textlayout.TextHints) {
	h.hints = hints
	h.gotHints = true
}

// factoryOf builds a ModeFactory that serves the given instances by ID and
// records the IDs it was asked for.
func factoryOf(asked *[]string, instances ...ModeInstance) ModeFactory {
	byID := map[string]ModeInstance{}
	for _, in := range instances {
		byID[in.ID()] = in
	}
	return func(id string, _ textlayout.TextHints) (ModeInstance, bool) {
		if asked != nil {
			*asked = append(*asked, id)
		}
		in, ok := byID[id]
		return in, ok
	}
}

// newTestRegion creates a standalone region on its own surface-backed buffer.
func newTestRegion(t *testing.T, name string, bounds image.Rectangle) *Region {
	t.Helper()
	r, _ := newTestRegionVD(t, name, bounds)
	return r
}

// newTestRegionVD is newTestRegion that also returns the backing display so a
// test can read the pixels the region wrote.
func newTestRegionVD(t *testing.T, name string, bounds image.Rectangle) (*Region, *VirtualDisplay) {
	t.Helper()
	vd, err := NewVirtualDisplay(bounds)
	if err != nil {
		t.Fatal(err)
	}
	rm := NewRegionManager(vd)
	if err := rm.Allocate(RegionSpec{Name: name, Bounds: vd.Bounds()}); err != nil {
		t.Fatal(err)
	}
	r, _ := rm.Region(0)
	return r, vd
}

// fill paints every pixel of rect in img with c.
func fill(img *image.RGBA, rect image.Rectangle, c color.RGBA) {
	draw.Draw(img, rect, image.NewUniform(c), image.Point{}, draw.Src)
}

func pixel(img *image.RGBA, x, y int) color.RGBA {
	return img.RGBAAt(x+img.Rect.Min.X, y+img.Rect.Min.Y)
}

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 255, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
	black = color.RGBA{0, 0, 0, 255}
)
