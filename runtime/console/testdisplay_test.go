package console_test

import (
	"image"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
)

// testRegion describes one region of a test display, in allocation order.
// Index is documentation only: a region's index is its position.
type testRegion struct {
	Index      int
	Name       string
	Controller string
	Modes      []string
	Default    string
}

// stubMode is a mode instance that draws nothing.
type stubMode struct{ id string }

func (m *stubMode) ID() string                     { return m.id }
func (m *stubMode) Activate()                      {}
func (m *stubMode) Deactivate()                    {}
func (m *stubMode) ActionHandler() modeapi.Handler { return nil }
func (m *stubMode) BuildView() style.ViewData      { return style.ViewData{} }
func (m *stubMode) RenderCacheKey() uint32         { return 0 }

type fataler interface {
	Helper()
	Fatalf(format string, args ...any)
}

// newTestDisplay returns a RegionManager with the given regions side by
// side, each starting in its default mode, and a factory that builds a
// stubMode for any mode ID.
func newTestDisplay(t fataler, regions ...testRegion) *region.RegionManager {
	t.Helper()
	const w, h = 64, 32
	n := len(regions)
	if n == 0 {
		n = 1
	}
	vd, err := region.NewVirtualDisplay(image.Rect(0, 0, w*n, h))
	if err != nil {
		t.Fatalf("virtual display: %v", err)
	}
	rm, err := region.NewRegionManagerWithScreens(vd, nil)
	if err != nil {
		t.Fatalf("region manager: %v", err)
	}
	rm.SetModeFactory(func(id modeapi.ModeID, _ modeapi.Env) (modeapi.ModeInstance, bool) {
		return &stubMode{id: string(id)}, true
	})
	for i, tr := range regions {
		spec := region.RegionSpec{
			Name:        tr.Name,
			Controller:  tr.Controller,
			Bounds:      image.Rect(w*i, 0, w*(i+1), h),
			Modes:       tr.Modes,
			DefaultMode: tr.Default,
		}
		if err := rm.Allocate(spec); err != nil {
			t.Fatalf("allocate %q: %v", tr.Name, err)
		}
	}
	return rm
}
