package coordinator_test

import (
	"image"
	"reflect"
	"sync"
	"testing"

	"github.com/databeast/cyberhud/display/coordinator"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// stubMode is the smallest region.ModeInstance that lets a live region switch.
type stubMode struct{ id string }

func (s *stubMode) ID() string                    { return s.id }
func (s *stubMode) Activate()                     {}
func (s *stubMode) Deactivate()                   {}
func (s *stubMode) ActionHandler() action.Handler { return nil }
func (s *stubMode) BuildView() style.ViewData     { return style.ViewData{} }
func (s *stubMode) RenderCacheKey() uint32        { return 0 }

func anyModeFactory(id string, _ textlayout.TextHints) (region.ModeInstance, bool) {
	return &stubMode{id: id}, true
}

// liveManager builds a two-region RegionManager whose regions can switch mode.
func liveManager(t *testing.T) *region.RegionManager {
	t.Helper()
	vd, err := region.NewVirtualDisplay(image.Rect(0, 0, 30, 10))
	if err != nil {
		t.Fatal(err)
	}
	rm := region.NewRegionManager(vd)
	err = rm.AllocateLayout(region.RegionLayout{Specs: []region.RegionSpec{
		{Name: "live-a", Controller: " ST7789 ", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"clock", "dashboard", "menu"}, DefaultMode: "clock"},
		{Name: "live-b", Controller: "st7735s", Bounds: image.Rect(10, 0, 20, 10), Modes: []string{"menu"}, DefaultMode: "menu"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rm.Regions() {
		r.SetModeFactory(anyModeFactory)
	}
	return rm
}

func snapshotState() *coordinator.State {
	return coordinator.NewState(
		coordinator.Region{Index: 0, Name: "snap-a", Modes: []string{"x", "y", "z"}, Default: "x"},
		coordinator.Region{Index: 4, Name: "snap-b", Modes: []string{"p"}},
	)
}

func TestResetNormalizesEverythingItStores(t *testing.T) {
	s := coordinator.NewState(coordinator.Region{
		Index:      2,
		Name:       "  Main Panel ",
		Controller: "  ST7789 ",
		Modes:      []string{" Clock ", "DASHBOARD", "clock", "", "   ", "Menu"},
		Default:    "  dashboard\t",
	})
	got, ok := s.Region(2)
	if !ok {
		t.Fatal("region 2 missing")
	}
	if got.Name != "Main Panel" {
		t.Errorf("Name = %q, want trimmed with case kept", got.Name)
	}
	if got.Controller != "st7789" {
		t.Errorf("Controller = %q, want lowercased and trimmed", got.Controller)
	}
	if want := []string{"clock", "dashboard", "menu"}; !reflect.DeepEqual(got.Modes, want) {
		t.Errorf("Modes = %v, want %v (lowercased, de-duplicated, blanks dropped, order kept)", got.Modes, want)
	}
	if got.Current != "dashboard" {
		t.Errorf("Current = %q: the default must match case- and whitespace-insensitively", got.Current)
	}
}

func TestDefaultThatIsNotAdvertisedFallsBackToFirstMode(t *testing.T) {
	s := coordinator.NewState(
		coordinator.Region{Index: 0, Modes: []string{"a", "b"}, Default: "ghost"},
		coordinator.Region{Index: 1, Modes: []string{"a", "b"}},
	)
	for _, idx := range []int{0, 1} {
		if got := s.CurrentMode(idx); got != "a" {
			t.Errorf("region %d current = %q, want the first mode a", idx, got)
		}
	}
}

func TestResetSkipsNegativeIndexesAndLastDuplicateWins(t *testing.T) {
	s := coordinator.NewState(
		coordinator.Region{Index: -1, Name: "neg", Modes: []string{"a"}},
		coordinator.Region{Index: 0, Name: "first", Modes: []string{"a"}},
		coordinator.Region{Index: 0, Name: "second", Modes: []string{"b"}},
	)
	st := s.Status()
	if len(st) != 1 || st[0].Index != 0 || st[0].Name != "second" {
		t.Fatalf("status = %+v, want only region 0 named second", st)
	}
	if s.HasRegion(-1) {
		t.Error("negative index reported as configured")
	}
}

func TestResetReplacesPreviousRegionsAndModeProgress(t *testing.T) {
	s := snapshotState()
	if _, err := s.Next(0); err != nil {
		t.Fatal(err)
	}
	s.Reset([]coordinator.Region{{Index: 1, Name: "fresh", Modes: []string{"m"}}})

	if s.HasRegion(0) || s.HasRegion(4) {
		t.Error("regions from before Reset survived")
	}
	if got := s.CurrentMode(1); got != "m" {
		t.Errorf("CurrentMode(1) = %q", got)
	}
}

func TestResetFallbackAppliesOnlyToRegionsWithoutModes(t *testing.T) {
	s := coordinator.NewState()
	s.ResetWithFallback([]coordinator.Region{
		{Index: 0, Name: "bare"},
		{Index: 1, Name: "blank", Modes: []string{" ", ""}},
		{Index: 2, Name: "full", Modes: []string{"clock"}},
	}, "standby")

	for idx, want := range map[int][]string{0: {"standby"}, 1: {"standby"}, 2: {"clock"}} {
		got, _ := s.Region(idx)
		if !reflect.DeepEqual(got.Modes, want) || got.Current != want[0] {
			t.Errorf("region %d = %v / %q, want %v", idx, got.Modes, got.Current, want)
		}
	}
	s2 := coordinator.NewState(coordinator.Region{Index: 0, Name: "bare"})
	if got := s2.CurrentMode(0); got != "dashboard" {
		t.Errorf("Reset's own fallback = %q, want dashboard", got)
	}
}

// Every other mode name the State stores is lowercased and trimmed, and Set and
// the lookup helpers normalize their argument before comparing. A fallback that
// is stored raw can then never be selected by name.
func TestFallbackModeIsNormalizedLikeEveryOtherMode(t *testing.T) {
	s := coordinator.NewState()
	s.ResetWithFallback([]coordinator.Region{{Index: 0, Name: "bare"}}, "  Standby ")

	got, _ := s.Region(0)
	if !reflect.DeepEqual(got.Modes, []string{"standby"}) {
		t.Fatalf("Modes = %q, want [standby]", got.Modes)
	}
	if _, err := s.Set(0, "standby"); err != nil {
		t.Fatalf("the fallback mode cannot be selected by its own name: %v", err)
	}
}

func TestBlankFallbackLeavesRegionWithoutModesAndDoesNotPanic(t *testing.T) {
	s := coordinator.NewState()
	s.ResetWithFallback([]coordinator.Region{{Index: 0, Name: "bare"}}, "   ")

	if got := s.CurrentMode(0); got != "" {
		t.Errorf("CurrentMode = %q, want empty", got)
	}
	if _, err := s.Next(0); err == nil {
		t.Error("Next on a region with no modes must error")
	}
	if _, err := s.Prev(0); err == nil {
		t.Error("Prev on a region with no modes must error")
	}
}

func TestUnknownRegionOperations(t *testing.T) {
	s := coordinator.NewState()
	if got := s.Status(); got == nil || len(got) != 0 {
		t.Errorf("Status() on an empty state = %#v, want an empty non-nil slice", got)
	}
	if got := s.Definitions(); got == nil || len(got) != 0 {
		t.Errorf("Definitions() on an empty state = %#v", got)
	}
	if _, ok := s.Region(0); ok {
		t.Error("Region(0) ok on empty state")
	}
	if got := s.CurrentMode(0); got != "" {
		t.Errorf("CurrentMode = %q", got)
	}
	for name, fn := range map[string]func() error{
		"Set":  func() error { _, err := s.Set(0, "a"); return err },
		"Next": func() error { _, err := s.Next(0); return err },
		"Prev": func() error { _, err := s.Prev(0); return err },
	} {
		if fn() == nil {
			t.Errorf("%s on an unknown region returned no error", name)
		}
	}
}

func TestSetSelectsCaseInsensitivelyAndRejectsUnknownModes(t *testing.T) {
	s := snapshotState()

	if got, err := s.Set(0, "  Z "); err != nil || got != "z" {
		t.Fatalf("Set = %q, %v; want z", got, err)
	}
	if got := s.CurrentMode(0); got != "z" {
		t.Fatalf("CurrentMode = %q after Set", got)
	}
	if _, err := s.Set(0, "nope"); err == nil {
		t.Fatal("unsupported mode accepted")
	}
	if got := s.CurrentMode(0); got != "z" {
		t.Fatalf("a rejected Set moved the region to %q", got)
	}
	if _, err := s.Set(0, ""); err == nil {
		t.Fatal("empty mode accepted")
	}
}

func TestNextAndPrevWrapInBothDirections(t *testing.T) {
	s := snapshotState() // x y z, starts at x

	var forward []string
	for i := 0; i < 4; i++ {
		got, err := s.Next(0)
		if err != nil {
			t.Fatal(err)
		}
		forward = append(forward, got)
	}
	if want := []string{"y", "z", "x", "y"}; !reflect.DeepEqual(forward, want) {
		t.Fatalf("Next sequence = %v, want %v", forward, want)
	}

	_, _ = s.Set(0, "x")
	var backward []string
	for i := 0; i < 4; i++ {
		got, err := s.Prev(0)
		if err != nil {
			t.Fatal(err)
		}
		backward = append(backward, got)
	}
	if want := []string{"z", "y", "x", "z"}; !reflect.DeepEqual(backward, want) {
		t.Fatalf("Prev sequence = %v, want %v", backward, want)
	}

	// A single-mode region cycles onto itself.
	if got, err := s.Next(4); err != nil || got != "p" {
		t.Errorf("Next on a one-mode region = %q, %v", got, err)
	}
	if got, err := s.Prev(4); err != nil || got != "p" {
		t.Errorf("Prev on a one-mode region = %q, %v", got, err)
	}
}

func TestCurrentModeByName(t *testing.T) {
	s := snapshotState()
	_, _ = s.Set(0, "y")

	for name, want := range map[string]string{
		"snap-a":    "y",
		"  SNAP-A ": "y",
		"snap-b":    "p",
		"":          "",
		"   ":       "",
		"missing":   "",
	} {
		if got := s.CurrentModeByName(name); got != want {
			t.Errorf("CurrentModeByName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestStatusIsSortedAndReturnsCopies(t *testing.T) {
	s := coordinator.NewState(
		coordinator.Region{Index: 7, Name: "c", Modes: []string{"m"}},
		coordinator.Region{Index: 1, Name: "a", Modes: []string{"m"}},
		coordinator.Region{Index: 3, Name: "b", Modes: []string{"m", "n"}},
	)
	st := s.Status()
	var idx []int
	for _, r := range st {
		idx = append(idx, r.Index)
	}
	if !reflect.DeepEqual(idx, []int{1, 3, 7}) {
		t.Fatalf("Status order = %v", idx)
	}

	st[1].Modes[0] = "mutated"
	if got, _ := s.Region(3); got.Modes[0] != "m" {
		t.Error("Status exposes the State's own mode slice")
	}
	one, _ := s.Region(3)
	one.Modes[1] = "mutated"
	if got, _ := s.Region(3); got.Modes[1] != "n" {
		t.Error("Region exposes the State's own mode slice")
	}
}

func TestDefinitionsFollowStatus(t *testing.T) {
	s := coordinator.NewState(
		coordinator.Region{Index: 5, Name: "five", Controller: "CTL", Modes: []string{"menu", "custom-q"}, Default: "custom-q"},
		coordinator.Region{Index: 2, Name: "two", Modes: []string{"menu"}},
	)
	defs := s.Definitions()
	if len(defs) != 2 || defs[0].Index != 2 || defs[1].Index != 5 {
		t.Fatalf("definitions order/length wrong: %+v", defs)
	}
	d := defs[1]
	if d.Name != "five" || d.Controller != "ctl" || d.Current != "custom-q" || len(d.Modes) != 2 {
		t.Fatalf("definition = %+v", d)
	}
}

func TestConcurrentUseIsRaceFree(t *testing.T) {
	s := snapshotState()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				switch (i + j) % 6 {
				case 0:
					_, _ = s.Next(0)
				case 1:
					_, _ = s.Prev(0)
				case 2:
					_, _ = s.Set(0, "y")
				case 3:
					_ = s.Status()
				case 4:
					_ = s.CurrentModeByName("snap-a")
				case 5:
					s.Bind(nil)
				}
			}
		}(i)
	}
	wg.Wait()
}

func TestBoundStateReadsFromTheLiveManagerNotTheSnapshot(t *testing.T) {
	s := snapshotState()
	s.Bind(liveManager(t))

	if s.HasRegion(4) {
		t.Error("snapshot region 4 is still visible after Bind")
	}
	if !s.HasRegion(1) {
		t.Error("live region 1 is not visible after Bind")
	}
	st := s.Status()
	if len(st) != 2 || st[0].Name != "live-a" || st[1].Name != "live-b" {
		t.Fatalf("Status = %+v, want the live regions", st)
	}
	if st[0].Index != 0 || st[1].Index != 1 {
		t.Errorf("indexes = %d,%d", st[0].Index, st[1].Index)
	}
	if st[0].Current != "clock" || st[1].Current != "menu" {
		t.Errorf("current modes = %q,%q", st[0].Current, st[1].Current)
	}
	if st[0].Controller != "st7789" {
		t.Errorf("controller = %q, want the manager's normalized value", st[0].Controller)
	}
	if !reflect.DeepEqual(st[0].Modes, []string{"clock", "dashboard", "menu"}) {
		t.Errorf("modes = %v", st[0].Modes)
	}
	if got := s.CurrentMode(0); got != "clock" {
		t.Errorf("CurrentMode(0) = %q", got)
	}
	if got := s.CurrentModeByName("LIVE-B"); got != "menu" {
		t.Errorf("CurrentModeByName = %q", got)
	}
	if got := s.CurrentModeByName("snap-a"); got != "" {
		t.Errorf("snapshot name resolved after Bind: %q", got)
	}
}

func TestBoundRegionLookup(t *testing.T) {
	s := coordinator.NewState()
	s.Bind(liveManager(t))

	got, ok := s.Region(1)
	if !ok || got.Name != "live-b" || got.Index != 1 || got.Current != "menu" || got.Controller != "st7735s" {
		t.Fatalf("Region(1) = %+v, %v", got, ok)
	}
	if _, ok := s.Region(2); ok {
		t.Error("Region(2) found")
	}
	if _, ok := s.Region(-1); ok {
		t.Error("Region(-1) found")
	}
	if s.HasRegion(2) {
		t.Error("HasRegion(2)")
	}
}

func TestBoundWritesGoThroughTheManager(t *testing.T) {
	rm := liveManager(t)
	s := coordinator.NewState()
	s.Bind(rm)

	if got, err := s.Set(0, "dashboard"); err != nil || got != "dashboard" {
		t.Fatalf("Set = %q, %v", got, err)
	}
	if rm.CurrentMode(0) != "dashboard" {
		t.Fatalf("manager mode = %q; the write never reached it", rm.CurrentMode(0))
	}
	if got, err := s.Next(0); err != nil || got != "menu" {
		t.Fatalf("Next = %q, %v", got, err)
	}
	if got, err := s.Next(0); err != nil || got != "clock" {
		t.Fatalf("Next must wrap, got %q, %v", got, err)
	}
	if got, err := s.Prev(0); err != nil || got != "menu" {
		t.Fatalf("Prev must wrap, got %q, %v", got, err)
	}
	if rm.CurrentMode(0) != "menu" {
		t.Fatalf("manager mode = %q after Prev", rm.CurrentMode(0))
	}

	if _, err := s.Set(0, "not-allowed-here"); err == nil {
		t.Error("a mode outside the region's list was accepted")
	}
	if _, err := s.Set(9, "clock"); err == nil {
		t.Error("unknown region accepted")
	}
	if _, err := s.Next(9); err == nil {
		t.Error("Next on unknown region accepted")
	}
	if _, err := s.Prev(9); err == nil {
		t.Error("Prev on unknown region accepted")
	}
	if rm.CurrentMode(0) != "menu" {
		t.Error("a failed write changed the live mode")
	}
}

func TestBoundStatusAndDefinitionsCopyTheirSlices(t *testing.T) {
	rm := liveManager(t)
	s := coordinator.NewState()
	s.Bind(rm)

	st := s.Status()
	st[0].Modes[0] = "mutated"
	r, _ := rm.Region(0)
	if r.Modes()[0] != "clock" {
		t.Error("Status leaks the manager's mode slice")
	}

	defs := s.Definitions()
	if len(defs) != 2 || defs[0].Name != "live-a" || defs[0].Current != "clock" || defs[1].Index != 1 {
		t.Fatalf("Definitions = %+v", defs)
	}
	if len(defs[0].Modes) != 3 || defs[0].Controller != "st7789" {
		t.Fatalf("definition 0 = %+v", defs[0])
	}
}

func TestBoundGeometryWithNoRegions(t *testing.T) {
	vd, _ := region.NewVirtualDisplay(image.Rect(0, 0, 64, 32))
	s := coordinator.NewState()
	s.Bind(region.NewRegionManager(vd))

	g := s.Geometry()
	if g.VirtualW != 64 || g.VirtualH != 32 {
		t.Errorf("virtual size %dx%d", g.VirtualW, g.VirtualH)
	}
	if g.Regions == nil || len(g.Regions) != 0 {
		t.Errorf("Regions = %#v, want empty non-nil", g.Regions)
	}
}

func TestGeometryReportsRegionsAtTheirOffsets(t *testing.T) {
	s := coordinator.NewState()
	s.Bind(liveManager(t))
	g := s.Geometry()
	want := []coordinator.RegionGeometry{
		{Index: 0, Name: "live-a", X: 0, Y: 0, W: 10, H: 10},
		{Index: 1, Name: "live-b", X: 10, Y: 0, W: 10, H: 10},
	}
	if g.VirtualW != 30 || g.VirtualH != 10 || !reflect.DeepEqual(g.Regions, want) {
		t.Fatalf("geometry = %+v", g)
	}
}
