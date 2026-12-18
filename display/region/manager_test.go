package region

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
)

func newManager(t *testing.T, w, h int) *RegionManager {
	t.Helper()
	vd, err := NewVirtualDisplay(image.Rect(0, 0, w, h))
	if err != nil {
		t.Fatal(err)
	}
	return NewRegionManager(vd)
}

func TestAllocateRejectsInvalidSpecs(t *testing.T) {
	longName := strings.Repeat("x", 65)
	cases := []struct {
		name    string
		spec    RegionSpec
		wantSub string
	}{
		{"empty name", RegionSpec{Name: "", Bounds: image.Rect(0, 0, 5, 5)}, "name"},
		{"65 char name", RegionSpec{Name: longName, Bounds: image.Rect(0, 0, 5, 5)}, "64"},
		{"zero width", RegionSpec{Name: "z", Bounds: image.Rect(0, 0, 0, 5)}, "width"},
		{"zero height", RegionSpec{Name: "z", Bounds: image.Rect(0, 0, 5, 0)}, "height"},
		{"outside right edge", RegionSpec{Name: "o", Bounds: image.Rect(5, 0, 25, 5)}, "outside"},
		{"outside bottom edge", RegionSpec{Name: "o", Bounds: image.Rect(0, 5, 5, 25)}, "outside"},
		{"negative origin", RegionSpec{Name: "o", Bounds: image.Rect(-1, 0, 5, 5)}, "outside"},
		{"overlaps first", RegionSpec{Name: "b", Bounds: image.Rect(4, 4, 8, 8)}, "overlap"},
		{"duplicate name", RegionSpec{Name: "A", Bounds: image.Rect(10, 10, 12, 12)}, "already exists"},
		{"default mode not allowed", RegionSpec{Name: "m", Bounds: image.Rect(10, 10, 12, 12), DefaultMode: "x", Modes: []string{"y"}}, "not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rm := newManager(t, 20, 20)
			if err := rm.Allocate(RegionSpec{Name: "a", Bounds: image.Rect(0, 0, 5, 5)}); err != nil {
				t.Fatal(err)
			}
			err := rm.Allocate(tc.spec)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error %q does not mention %q", err, tc.wantSub)
			}
			if len(rm.Regions()) != 1 {
				t.Errorf("a rejected spec still allocated a region (%d regions)", len(rm.Regions()))
			}
		})
	}
}

func TestAllocateAcceptsTouchingAndMaximalBounds(t *testing.T) {
	rm := newManager(t, 30, 10)
	for _, spec := range []RegionSpec{
		{Name: "left", Bounds: image.Rect(0, 0, 10, 10)},
		{Name: "right", Bounds: image.Rect(10, 0, 20, 10)},                 // shares an edge, no overlap
		{Name: strings.Repeat("n", 64), Bounds: image.Rect(20, 0, 30, 10)}, // longest legal name, flush with the edge
	} {
		if err := rm.Allocate(spec); err != nil {
			t.Errorf("%s: %v", spec.Name, err)
		}
	}
	if _, ok := rm.RegionByName("RIGHT"); !ok {
		t.Error("lookup by name must be case-insensitive")
	}
}

func TestAllocateModeValidatorAppliesToDefaultMode(t *testing.T) {
	rm := newManager(t, 10, 10)
	rm.SetModeValidator(func(m string) bool { return m == "known" })

	if err := rm.Allocate(RegionSpec{Name: "bad", Bounds: image.Rect(0, 0, 5, 5), DefaultMode: "nope"}); err == nil {
		t.Fatal("unregistered default mode was accepted")
	}
	if err := rm.Allocate(RegionSpec{Name: "good", Bounds: image.Rect(0, 0, 5, 5), DefaultMode: "known"}); err != nil {
		t.Fatal(err)
	}
	rm.SetModeValidator(nil)
	if err := rm.Allocate(RegionSpec{Name: "any", Bounds: image.Rect(5, 5, 10, 10), DefaultMode: "whatever"}); err != nil {
		t.Fatalf("nil validator must accept every mode: %v", err)
	}
}

// Region.CurrentMode is documented as returning the mode "as a lowercase
// string". SetMode normalizes; allocation must too, or the same mode has two
// spellings depending on how it was selected.
func TestAllocateNormalizesDefaultMode(t *testing.T) {
	rm := newManager(t, 10, 10)
	err := rm.Allocate(RegionSpec{
		Name: "r", Bounds: image.Rect(0, 0, 10, 10),
		DefaultMode: "  Dashboard ", Modes: []string{"dashboard", "clock"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := rm.CurrentMode(0); got != "dashboard" {
		t.Fatalf("CurrentMode = %q, want %q", got, "dashboard")
	}
}

func TestFirstRegionOwnsInputFocusAndFocusMoves(t *testing.T) {
	rm := newManager(t, 20, 10)
	if rm.InputActiveRegion() != nil {
		t.Fatal("empty manager reports an input-active region")
	}
	_ = rm.Allocate(RegionSpec{Name: "a", Bounds: image.Rect(0, 0, 10, 10)})
	_ = rm.Allocate(RegionSpec{Name: "b", Bounds: image.Rect(10, 0, 20, 10)})

	if r := rm.InputActiveRegion(); r == nil || r.Name() != "a" {
		t.Fatalf("initial focus = %v, want a", r)
	}
	if err := rm.SetInputFocus("B"); err != nil {
		t.Fatal(err)
	}
	if r := rm.InputActiveRegion(); r == nil || r.Name() != "b" {
		t.Fatalf("focus after SetInputFocus = %v, want b", r)
	}
	a, _ := rm.Region(0)
	if a.HasInputFocus() {
		t.Error("previous region kept input focus")
	}
	if err := rm.SetInputFocus("missing"); err == nil {
		t.Error("focusing an unknown region must fail")
	}
	if r := rm.InputActiveRegion(); r == nil || r.Name() != "b" {
		t.Error("a failed SetInputFocus must not move focus")
	}
	if err := rm.SetInputFocus("0"); err != nil {
		t.Fatal(err)
	}
	if r := rm.InputActiveRegion(); r == nil || r.Name() != "a" {
		t.Error("focus by index failed")
	}
}

func TestAllocateLayoutIsAtomic(t *testing.T) {
	rm := newManager(t, 20, 10)
	err := rm.AllocateLayout(RegionLayout{Specs: []RegionSpec{
		{Name: "ok", Bounds: image.Rect(0, 0, 10, 10)},
		{Name: "overlap", Bounds: image.Rect(5, 0, 15, 10)},
		{Name: "OK", Bounds: image.Rect(10, 0, 20, 10)},
	}})
	if err == nil {
		t.Fatal("expected a combined error")
	}
	if n := len(rm.Regions()); n != 0 {
		t.Fatalf("%d regions allocated from a failing layout, want 0", n)
	}
	for _, want := range []string{"overlap", "already exists"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("combined error %q is missing %q", err, want)
		}
	}
	if !strings.Contains(err.Error(), "; ") {
		t.Errorf("errors should be joined with %q: %q", "; ", err)
	}
}

func TestAllocateLayoutAllocatesInOrderAndEmptyIsNoop(t *testing.T) {
	rm := newManager(t, 20, 10)
	if err := rm.AllocateLayout(RegionLayout{}); err != nil {
		t.Fatal(err)
	}
	if len(rm.Regions()) != 0 {
		t.Fatal("empty layout allocated something")
	}
	err := rm.AllocateLayout(RegionLayout{Specs: []RegionSpec{
		{Name: "one", Bounds: image.Rect(0, 0, 10, 10)},
		{Name: "two", Bounds: image.Rect(10, 0, 20, 10)},
	}})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, r := range rm.Regions() {
		names = append(names, r.Name())
	}
	if !reflect.DeepEqual(names, []string{"one", "two"}) {
		t.Fatalf("allocation order %v", names)
	}
}

func TestAllocateLayoutRejectsSpecOverlappingExistingRegion(t *testing.T) {
	rm := newManager(t, 20, 10)
	_ = rm.Allocate(RegionSpec{Name: "existing", Bounds: image.Rect(0, 0, 10, 10)})
	err := rm.AllocateLayout(RegionLayout{Specs: []RegionSpec{
		{Name: "new", Bounds: image.Rect(5, 0, 15, 10)},
	}})
	if err == nil || !strings.Contains(err.Error(), "existing") {
		t.Fatalf("got %v, want an overlap error naming the existing region", err)
	}
	if len(rm.Regions()) != 1 {
		t.Fatal("layout partially applied")
	}
}

// resolveTarget treats anything that parses as an integer as an index, so a
// region literally named "1" could be created but never addressed by name.
func TestRegionNamesThatLookLikeIndexesAreRejected(t *testing.T) {
	rm := newManager(t, 20, 10)
	for _, name := range []string{"0", "1", "42", "-1", "+3"} {
		if err := rm.Allocate(RegionSpec{Name: name, Bounds: image.Rect(0, 0, 5, 5)}); err == nil {
			t.Errorf("name %q was accepted but can never be targeted by name", name)
		}
	}
}

func TestTargetResolution(t *testing.T) {
	rm := newManager(t, 20, 10)
	_ = rm.Allocate(RegionSpec{Name: "alpha", Bounds: image.Rect(0, 0, 10, 10)})
	_ = rm.Allocate(RegionSpec{Name: "beta", Bounds: image.Rect(10, 0, 20, 10)})

	for target, want := range map[string]string{"0": "alpha", "1": "beta", "alpha": "alpha", "BETA": "beta"} {
		r, err := rm.resolveTarget(target)
		if err != nil || r.Name() != want {
			t.Errorf("resolveTarget(%q) = %v, %v; want %s", target, r, err, want)
		}
	}
	for _, target := range []string{"2", "-1", "gamma", ""} {
		if _, err := rm.resolveTarget(target); err == nil {
			t.Errorf("resolveTarget(%q) succeeded", target)
		}
	}
}

func TestRegionAccessorsBoundsAndCopies(t *testing.T) {
	rm := newManager(t, 10, 10)
	_ = rm.Allocate(RegionSpec{Name: "a", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"x", "y"}})

	if _, ok := rm.Region(-1); ok {
		t.Error("index -1 resolved")
	}
	if _, ok := rm.Region(1); ok {
		t.Error("index == len resolved")
	}
	if !rm.HasRegion(0) || rm.HasRegion(1) || rm.HasRegion(-1) {
		t.Error("HasRegion disagrees with Region")
	}

	rs := rm.Regions()
	rs[0] = nil
	if r, _ := rm.Region(0); r == nil {
		t.Error("Regions() exposes the internal slice")
	}
	r, _ := rm.Region(0)
	ms := r.Modes()
	ms[0] = "mutated"
	if r.Modes()[0] != "x" {
		t.Error("Modes() exposes the internal slice")
	}
	if rm.CurrentMode(5) != "" || rm.CurrentModeByName("nope") != "" {
		t.Error("unknown region must report an empty mode")
	}
	if rm.VirtualBounds() != image.Rect(0, 0, 10, 10) {
		t.Errorf("VirtualBounds = %v", rm.VirtualBounds())
	}
	if (&RegionManager{}).VirtualBounds() != (image.Rectangle{}) {
		t.Error("VirtualBounds with no display must be the zero rectangle")
	}
}

func TestAllocatedRegionSurfaceWritesReachTheVirtualDisplay(t *testing.T) {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 20, 10))
	rm := NewRegionManager(vd)
	_ = rm.Allocate(RegionSpec{Name: "left", Bounds: image.Rect(0, 0, 10, 10)})
	_ = rm.Allocate(RegionSpec{Name: "right", Bounds: image.Rect(10, 0, 20, 10)})

	right, _ := rm.Region(1)
	right.Surface().DrawRect(image.Rect(0, 0, 1, 1), red)

	if got := vd.FrameBuffer().RGBAAt(10, 0); got != red {
		t.Fatalf("region-local (0,0) of 'right' landed as %v at vd (10,0)", got)
	}
	if got := vd.FrameBuffer().RGBAAt(0, 0); got.A != 0 {
		t.Fatalf("write leaked into the neighbouring region: %v", got)
	}
}

func TestNormalizeModeListAndModeAllowed(t *testing.T) {
	got := normalizeModeList([]string{" Clock ", "clock", "", "  ", "WIFI", "wifi "})
	if want := []string{"clock", "wifi"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeModeList = %v, want %v", got, want)
	}

	if modeAllowed(nil, "") || modeAllowed([]string{"a"}, "  ") {
		t.Error("blank mode must never be allowed")
	}
	if !modeAllowed(nil, "anything") {
		t.Error("empty allow-list means unrestricted")
	}
	if !modeAllowed([]string{"clock"}, " CLOCK ") {
		t.Error("allow-list match must ignore case and whitespace")
	}
	if modeAllowed([]string{"clock"}, "wifi") {
		t.Error("mode outside the allow-list was allowed")
	}
}

func TestNextAndPrevCycleAndFallBack(t *testing.T) {
	rm := newManager(t, 10, 10)
	_ = rm.Allocate(RegionSpec{Name: "r", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"a", "b", "c"}})
	r, _ := rm.Region(0)
	r.SetModeFactory(factoryOf(nil, &stubInstance{id: "a"}, &stubInstance{id: "b"}, &stubInstance{id: "c"}))

	// No current mode: Next starts at the first, Prev at the last.
	if got, err := rm.Next(0); err != nil || got != "a" {
		t.Fatalf("Next from unset = %q, %v; want a", got, err)
	}
	if got, _ := rm.Next(0); got != "b" {
		t.Fatalf("Next = %q, want b", got)
	}
	if got, _ := rm.Next(0); got != "c" {
		t.Fatalf("Next = %q, want c", got)
	}
	if got, _ := rm.Next(0); got != "a" {
		t.Fatalf("Next must wrap to a, got %q", got)
	}
	if got, _ := rm.Prev(0); got != "c" {
		t.Fatalf("Prev must wrap to c, got %q", got)
	}
	if got, _ := rm.Prev(0); got != "b" {
		t.Fatalf("Prev = %q, want b", got)
	}

	r.UpdateMode("elsewhere")
	if got, _ := rm.Prev(0); got != "c" {
		t.Fatalf("Prev from an unknown mode = %q, want the last (c)", got)
	}
	r.UpdateMode("elsewhere")
	if got, _ := rm.Next(0); got != "a" {
		t.Fatalf("Next from an unknown mode = %q, want the first (a)", got)
	}
}

func TestNextPrevSetErrors(t *testing.T) {
	rm := newManager(t, 10, 10)
	_ = rm.Allocate(RegionSpec{Name: "r", Bounds: image.Rect(0, 0, 10, 10)})
	for name, fn := range map[string]func() error{
		"Next missing": func() error { _, err := rm.Next(3); return err },
		"Prev missing": func() error { _, err := rm.Prev(3); return err },
		"Set missing":  func() error { _, err := rm.Set(3, "x"); return err },
		"Next no mode": func() error { _, err := rm.Next(0); return err },
		"Prev no mode": func() error { _, err := rm.Prev(0); return err },
	} {
		if fn() == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestSetModeChecksValidatorThenAllowList(t *testing.T) {
	rm := newManager(t, 10, 10)
	_ = rm.Allocate(RegionSpec{Name: "r", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"clock"}})
	r, _ := rm.Region(0)
	r.SetModeFactory(factoryOf(nil, &stubInstance{id: "clock"}, &stubInstance{id: "wifi"}))
	rm.SetModeValidator(func(m string) bool { return m != "ghost" })

	if err := rm.SetMode("r", "ghost"); !IsSwitchError(err, modeapi.ErrUnknownMode) {
		t.Errorf("validator rejection = %v", err)
	}
	if err := rm.SetMode("r", "wifi"); !IsSwitchError(err, modeapi.ErrNotAllowed) {
		t.Errorf("allow-list rejection = %v", err)
	}
	if rm.CurrentMode(0) != "" {
		t.Error("a rejected SetMode changed the region's mode")
	}
	if got, err := rm.Set(0, "clock"); err != nil || got != "clock" {
		t.Fatalf("Set = %q, %v", got, err)
	}
	if err := rm.SetMode("nobody", "clock"); err == nil {
		t.Error("unknown target accepted")
	}
}

func TestStatusReportsAllocationOrder(t *testing.T) {
	rm := newManager(t, 20, 10)
	_ = rm.Allocate(RegionSpec{Name: "a", Controller: " CtlA ", Bounds: image.Rect(0, 0, 10, 10), Modes: []string{"x"}})
	_ = rm.Allocate(RegionSpec{Name: "b", Bounds: image.Rect(10, 0, 20, 10)})

	st := rm.Status()
	if len(st) != 2 || st[0].Index != 0 || st[1].Index != 1 || st[0].Name != "a" || st[1].Name != "b" {
		t.Fatalf("status = %+v", st)
	}
	if st[0].Controller != "ctla" {
		t.Errorf("controller = %q, want normalized %q", st[0].Controller, "ctla")
	}
	if !reflect.DeepEqual(st[0].Modes, []string{"x"}) {
		t.Errorf("modes = %v", st[0].Modes)
	}
	defs := rm.Definitions()
	if len(defs) != 2 || defs[0].Name != "a" || defs[1].Index != 1 {
		t.Fatalf("definitions = %+v", defs)
	}
}

// A ref parsed before a layout replacement names no region after it, even
// though index 0 and the surface name still resolve to a (new) region (Req
// 37.3).
func TestStaleRegionRefIsErrNoRegion(t *testing.T) {
	rm, _ := newReplaceManager(t)
	ref, err := rm.ParseRef("0")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rm.SwitchRef(ref, "cpu", modeapi.CauseConsole); err != nil {
		t.Fatalf("SwitchRef on a live ref: %v", err)
	}

	slices, err := SlicesFromPreset(PresetTwoHorizontal, image.Pt(480, 800))
	if err != nil {
		t.Fatal(err)
	}
	if err := rm.ReplaceLayout("main", slices); err != nil {
		t.Fatal(err)
	}

	if _, _, ok := rm.Lookup(ref); ok {
		t.Error("a stale ref still resolves")
	}
	for name, call := range map[string]func() error{
		"SwitchRef": func() error { _, err := rm.SwitchRef(ref, "clock", modeapi.CauseConsole); return err },
		"NextRef":   func() error { _, err := rm.NextRef(ref); return err },
		"PrevRef":   func() error { _, err := rm.PrevRef(ref); return err },
	} {
		if err := call(); !IsSwitchError(err, modeapi.ErrNoRegion) {
			t.Errorf("%s on a stale ref = %v, want ErrNoRegion", name, err)
		}
	}
	fresh, err := rm.ParseRef("0")
	if err != nil || fresh == ref {
		t.Fatalf("ParseRef(0) after the replacement = %v, %v; want a new ref", fresh, err)
	}
	if _, err := rm.ParseRef("nowhere"); !IsSwitchError(err, modeapi.ErrNoRegion) {
		t.Errorf("ParseRef(unknown) = %v, want ErrNoRegion", err)
	}
}
