package region

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
)

// replaceStubMode is a minimal modeapi.ModeInstance for layout replacement tests.
type replaceStubMode struct {
	id          string
	activated   int
	deactivated int
}

func (m *replaceStubMode) ID() string                     { return m.id }
func (m *replaceStubMode) Activate()                      { m.activated++ }
func (m *replaceStubMode) Deactivate()                    { m.deactivated++ }
func (m *replaceStubMode) ActionHandler() modeapi.Handler { return nil }
func (m *replaceStubMode) BuildView() style.ViewData      { return style.ViewData{} }
func (m *replaceStubMode) RenderCacheKey() uint32         { return 0 }

// newReplaceManager returns a manager over one 480x800 screen named "main"
// holding a single region, "default", showing mode "clock".
func newReplaceManager(t *testing.T) (*RegionManager, *[]*replaceStubMode) {
	t.Helper()
	screens := []ScreenPosition{declared(ScreenPosition{Index: 0, Name: "main", Bounds: image.Rect(0, 0, 480, 800)})}
	vd, err := NewVirtualDisplayFromScreens(screens)
	if err != nil {
		t.Fatal(err)
	}
	rm, err := NewRegionManagerWithScreens(vd, screens)
	if err != nil {
		t.Fatal(err)
	}
	made := &[]*replaceStubMode{}
	rm.SetModeFactory(func(mid modeapi.ModeID, _ modeapi.Env) (modeapi.ModeInstance, bool) {
		id := string(mid)
		m := &replaceStubMode{id: id}
		*made = append(*made, m)
		return m, true
	})
	err = rm.Allocate(RegionSpec{
		Name:        "default",
		Bounds:      vd.Bounds(),
		DefaultMode: "clock",
		Modes:       []string{"clock", "cpu"},
	})
	if err != nil {
		t.Fatal(err)
	}
	r, _ := rm.Region(0)
	if err := SetModeForTesting(r, "clock"); err != nil {
		t.Fatal(err)
	}
	return rm, made
}

func TestReplaceLayoutFirstRegionInheritsMode(t *testing.T) {
	rm, made := newReplaceManager(t)
	old, _ := rm.Region(0)
	oldInstance := old.Instance().(*replaceStubMode)

	slices, err := SlicesFromPreset(PresetTwoHorizontal, image.Pt(480, 800))
	if err != nil {
		t.Fatal(err)
	}
	slices[1].Alias = "side"
	if err := rm.ReplaceLayout("main", slices); err != nil {
		t.Fatal(err)
	}

	regions := rm.Regions()
	if len(regions) != 2 {
		t.Fatalf("got %d regions, want 2", len(regions))
	}
	if regions[0].Name() != "main.0" || regions[1].Name() != "main.1" {
		t.Errorf("got names %q and %q", regions[0].Name(), regions[1].Name())
	}
	if got := regions[0].CurrentMode(); got != "clock" {
		t.Errorf("first region mode = %q, want clock", got)
	}
	if got := regions[1].CurrentMode(); got != "" {
		t.Errorf("second region mode = %q, want none", got)
	}
	if regions[0].Bounds() != image.Rect(0, 0, 240, 800) || regions[1].Bounds() != image.Rect(240, 0, 480, 800) {
		t.Errorf("got bounds %v and %v", regions[0].Bounds(), regions[1].Bounds())
	}
	if oldInstance.deactivated != 1 {
		t.Errorf("old instance deactivated %d times, want 1", oldInstance.deactivated)
	}
	if len(*made) != 2 || (*made)[1].activated != 1 {
		t.Errorf("want a fresh activated instance for the new first region")
	}
	if _, ok := rm.RegionByName("default"); ok {
		t.Error("removed region is still addressable by name")
	}
	if r, ok := rm.RegionByName("SIDE"); !ok || r != regions[1] {
		t.Error("alias does not resolve to the second region")
	}
	if r, err := rm.resolveTarget("side"); err != nil || r != regions[1] {
		t.Errorf("resolveTarget(alias) = %v, %v", r, err)
	}
	if got := regions[0].Modes(); len(got) != 2 {
		t.Errorf("allowed modes = %v, want the old region's two", got)
	}
}

func TestReplaceLayoutRejectsInvalidAndKeepsOldLayout(t *testing.T) {
	rm, _ := newReplaceManager(t)
	bad := map[string][]Slice{
		"none":    {},
		"overlap": {{Bounds: image.Rect(0, 0, 300, 800)}, {Bounds: image.Rect(200, 0, 480, 800)}},
		"outside": {{Bounds: image.Rect(0, 0, 481, 800)}},
		"empty":   {{Bounds: image.Rect(10, 10, 10, 20)}},
		"numeric": {{Alias: "3", Bounds: image.Rect(0, 0, 100, 100)}},
		"dotted":  {{Alias: "main.1", Bounds: image.Rect(0, 0, 100, 100)}},
		"screen":  {{Alias: "main", Bounds: image.Rect(0, 0, 100, 100)}},
		"twice":   {{Alias: "a", Bounds: image.Rect(0, 0, 100, 100)}, {Alias: "A", Bounds: image.Rect(100, 0, 200, 100)}},
		"hyphen":  {{Alias: "-x", Bounds: image.Rect(0, 0, 100, 100)}},
	}
	for name, slices := range bad {
		if err := rm.ReplaceLayout("main", slices); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if err := rm.ReplaceLayout("nowhere", []Slice{{Bounds: image.Rect(0, 0, 10, 10)}}); err == nil {
		t.Error("unknown screen: want an error")
	}
	regions := rm.Regions()
	if len(regions) != 1 || regions[0].Name() != "default" || regions[0].CurrentMode() != "clock" {
		t.Errorf("layout changed after rejected requests: %d regions", len(regions))
	}
}

func TestReplaceLayoutQueuesWhileLoopOwnsRegions(t *testing.T) {
	rm, _ := newReplaceManager(t)
	rm.acquireForLoop()
	slices, _ := SlicesFromPreset(PresetFourCross, image.Pt(480, 800))
	if err := rm.ReplaceLayout("main", slices); err != nil {
		t.Fatal(err)
	}
	if got := len(rm.Regions()); got != 1 {
		t.Fatalf("layout changed before the loop applied it: %d regions", got)
	}
	removed, changed := rm.applyPendingLayouts()
	if !changed || len(removed) != 1 {
		t.Errorf("applyPendingLayouts = %d removed, changed=%v", len(removed), changed)
	}
	if got := len(rm.Regions()); got != 4 {
		t.Errorf("got %d regions, want 4", got)
	}
	if _, changed := rm.applyPendingLayouts(); changed {
		t.Error("queue was not drained")
	}
}

func TestReplaceLayoutKeepsOtherScreensAndFocus(t *testing.T) {
	screens := []ScreenPosition{
		declared(ScreenPosition{Index: 0, Name: "left", Bounds: image.Rect(0, 0, 100, 100)}),
		declared(ScreenPosition{Index: 1, Name: "right", Bounds: image.Rect(100, 0, 200, 100)}),
	}
	vd, err := NewVirtualDisplayFromScreens(screens)
	if err != nil {
		t.Fatal(err)
	}
	rm, err := NewRegionManagerWithScreens(vd, screens)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range screens {
		if err := rm.Allocate(RegionSpec{Name: s.Name, Bounds: s.Bounds}); err != nil {
			t.Fatal(err)
		}
	}
	right, _ := rm.RegionByName("right")
	slices, _ := SlicesFromPreset(PresetTwoVertical, image.Pt(100, 100))
	slices[0].Alias = "top"
	if err := rm.ReplaceLayout("left", slices); err != nil {
		t.Fatal(err)
	}
	regions := rm.Regions()
	if len(regions) != 3 || regions[2] != right {
		t.Fatalf("want left.0, left.1 then the untouched right region, got %d regions", len(regions))
	}
	if regions[0].Name() != "left.0" || regions[0].HasInputFocus() != true {
		t.Errorf("focus did not move to the new first region of the left screen")
	}
	if right.HasInputFocus() {
		t.Error("right region gained focus")
	}
	// An alias on one screen cannot be reused on another.
	other, _ := SlicesFromPreset(PresetTwoVertical, image.Pt(100, 100))
	other[0].Alias = "top"
	if err := rm.ReplaceLayout("right", other); err == nil {
		t.Error("alias already used on the left screen: want an error")
	}
}
