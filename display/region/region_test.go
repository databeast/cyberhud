package region

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

func TestSetModeWithoutFactoryPanics(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 8, 8))
	defer func() {
		if recover() == nil {
			t.Fatal("SetMode without a ModeFactory must panic")
		}
	}()
	_ = SetModeForTesting(r, "x")
}

func TestSetModeNormalizesIDBeforeFactoryAndCommits(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 8, 8))
	var asked []string
	in := &stubInstance{id: "clock"}
	r.SetModeFactory(factoryOf(&asked, in))

	if err := SetModeForTesting(r, "  CLock\t"); err != nil {
		t.Fatal(err)
	}
	if len(asked) != 1 || asked[0] != "clock" {
		t.Fatalf("factory asked for %q, want [clock]", asked)
	}
	if r.CurrentMode() != "clock" || r.Instance() != modeapi.ModeInstance(in) || in.activated != 1 {
		t.Fatalf("mode=%q instance=%v activated=%d", r.CurrentMode(), r.Instance(), in.activated)
	}
}

func TestSetModeOrdersActivateBeforeDeactivatingOld(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 8, 8))
	var log []string
	a := &stubInstance{id: "a", log: &log}
	b := &stubInstance{id: "b", log: &log}
	r.SetModeFactory(factoryOf(nil, a, b))

	_ = SetModeForTesting(r, "a")
	_ = SetModeForTesting(r, "b")
	// The old instance is deactivated on its own goroutine.
	r.waitForDeactivation("a")

	want := "activate:a,activate:b,deactivate:a"
	if got := strings.Join(log, ","); got != want {
		t.Fatalf("lifecycle order %s, want %s", got, want)
	}
	if a.deactivated != 1 || b.deactivated != 0 {
		t.Fatalf("deactivated a=%d b=%d", a.deactivated, b.deactivated)
	}
}

func TestSetModeUnknownModeChangesNothing(t *testing.T) {
	r, vd := newTestRegionVD(t, "r", image.Rect(0, 0, 4, 4))
	old := &stubInstance{id: "old"}
	r.SetModeFactory(factoryOf(nil, old))
	_ = SetModeForTesting(r, "old")
	r.Surface().DrawRect(image.Rect(0, 0, 4, 4), red)

	err := SetModeForTesting(r, "nope")
	if !IsSwitchError(err, modeapi.ErrUnknownMode) {
		t.Fatalf("err = %v", err)
	}
	if r.Instance() != modeapi.ModeInstance(old) || r.CurrentMode() != "old" || old.deactivated != 0 {
		t.Fatal("unknown mode disturbed the active mode")
	}
	if got := vd.FrameBuffer().RGBAAt(0, 0); got != red {
		t.Fatalf("unknown mode cleared the surface: %v", got)
	}
}

func TestSetModeClearsSurfaceToOpaqueBlackOnSuccess(t *testing.T) {
	r, vd := newTestRegionVD(t, "r", image.Rect(0, 0, 4, 4))
	r.SetModeFactory(factoryOf(nil, &stubInstance{id: "m"}))
	r.Surface().DrawRect(image.Rect(0, 0, 4, 4), red)

	if err := SetModeForTesting(r, "m"); err != nil {
		t.Fatal(err)
	}
	if got := vd.FrameBuffer().RGBAAt(2, 2); got != black {
		t.Fatalf("surface after a successful switch = %v, want opaque black", got)
	}
}

func TestSetModeFactoryPanicIsReturnedAndStateKept(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 4, 4))
	old := &stubInstance{id: "old"}
	r.SetModeFactory(factoryOf(nil, old))
	_ = SetModeForTesting(r, "old")

	r.SetModeFactory(func(modeapi.ModeID, modeapi.Env) (modeapi.ModeInstance, bool) { panic("boom") })
	err := SetModeForTesting(r, "x")
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v, want it to carry the panic value", err)
	}
	if r.Instance() != modeapi.ModeInstance(old) || r.CurrentMode() != "old" || old.deactivated != 0 {
		t.Fatal("factory panic disturbed the active mode")
	}
}

func TestSetModeActivatePanicKeepsPreviousModeAndCleansUpNewInstance(t *testing.T) {
	quietLogs(t)
	r := newTestRegion(t, "r", image.Rect(0, 0, 4, 4))
	old := &stubInstance{id: "old"}
	bad := &stubInstance{id: "bad", activateFn: func() { panic("activate boom") }}
	r.SetModeFactory(factoryOf(nil, old, bad))
	_ = SetModeForTesting(r, "old")

	err := SetModeForTesting(r, "bad")
	if err == nil || !strings.Contains(err.Error(), "activate boom") {
		t.Fatalf("err = %v", err)
	}
	if r.Instance() != modeapi.ModeInstance(old) || r.CurrentMode() != "old" {
		t.Fatal("failed activation replaced the active mode")
	}
	if old.deactivated != 0 {
		t.Error("previous mode was torn down although the switch failed")
	}
	if bad.deactivated != 1 {
		t.Errorf("half-activated instance was deactivated %d times, want 1", bad.deactivated)
	}
}

func TestSetModeSurvivesPanicDuringCleanupDeactivate(t *testing.T) {
	quietLogs(t)
	r := newTestRegion(t, "r", image.Rect(0, 0, 4, 4))
	bad := &stubInstance{
		id:           "bad",
		activateFn:   func() { panic("first") },
		deactivateFn: func() { panic("second") },
	}
	r.SetModeFactory(factoryOf(nil, bad))
	err := SetModeForTesting(r, "bad")
	if err == nil || !strings.Contains(err.Error(), "first") {
		t.Fatalf("err = %v, want the original activate panic", err)
	}
}

// A failed switch must leave the previous mode exactly as it was, including
// the speed of the clock it is animating on.
func TestFailedSetModeDoesNotResetTheClockSpeed(t *testing.T) {
	quietLogs(t)
	r := newTestRegion(t, "r", image.Rect(0, 0, 4, 4))
	clock := frameclock.NewManual(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
	r.SetClock(clock)
	r.SetModeFactory(factoryOf(nil,
		&stubInstance{id: "old"},
		&stubInstance{id: "bad", activateFn: func() { panic("x") }},
	))
	_ = SetModeForTesting(r, "old")
	if err := clock.SetSpeed(0.25); err != nil {
		t.Fatal(err)
	}

	if err := SetModeForTesting(r, "bad"); err == nil {
		t.Fatal("expected failure")
	}
	if clock.Speed() != 0.25 {
		t.Fatalf("clock speed is %v after a failed switch, want the previous mode's 0.25", clock.Speed())
	}
	if err := SetModeForTesting(r, "missing"); err == nil {
		t.Fatal("expected failure")
	}
	if clock.Speed() != 0.25 {
		t.Fatalf("clock speed is %v after an unknown-mode request, want 0.25", clock.Speed())
	}
}

func TestSetModePassesHintsAtConstruction(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 40, 20))
	h := &stubInstance{id: "h"}
	r.SetModeFactory(func(_ modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
		h.hints = env.Hints
		return h, true
	})
	if err := SetModeForTesting(r, "h"); err != nil {
		t.Fatal(err)
	}
	if h.hintsAtActive.PixelWidth != 40 || h.hintsAtActive.PixelHeight != 20 {
		t.Fatalf("Activate saw hints %dx%d, want 40x20 (hints must arrive at construction)", h.hintsAtActive.PixelWidth, h.hintsAtActive.PixelHeight)
	}
}

func TestSetClockNilPanicsAndReplaces(t *testing.T) {
	r := newTestRegion(t, "r", image.Rect(0, 0, 4, 4))
	c := frameclock.NewManual(time.Unix(0, 0))
	r.SetClock(c)
	if r.Clock() != c {
		t.Fatal("SetClock did not replace the clock")
	}
	defer func() {
		if recover() == nil {
			t.Fatal("SetClock(nil) must panic")
		}
	}()
	r.SetClock(nil)
}

func TestResolvePPICascade(t *testing.T) {
	cases := []struct{ screen, panel, config, want float64 }{
		{200, 150, 120, 200},
		{0, 150, 120, 150},
		{0, 0, 120, 120},
		{0, 0, 0, AssumedPPI},
		{-5, -5, -5, AssumedPPI},
	}
	for _, c := range cases {
		if got := resolvePPI(c.screen, c.panel, c.config); got != c.want {
			t.Errorf("resolvePPI(%v,%v,%v) = %v, want %v", c.screen, c.panel, c.config, got, c.want)
		}
	}
}

func twoScreens(leftHints func() textlayout.TextHints) []ScreenPosition {
	return []ScreenPosition{
		{Index: 0, Name: "left", Bounds: image.Rect(0, 0, 100, 50), HintProvider: leftHints, PPI: 200},
		{Index: 1, Name: "right", Bounds: image.Rect(100, 0, 200, 50), PPI: 0},
	}
}

func newHintRegion(bounds image.Rectangle, screens []ScreenPosition, product string) *Region {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 200, 50))
	return NewRegionWithScreens("r", bounds, surface.NewFromSubImage(vd.FrameBuffer(), bounds), screens, product, 150, 120)
}

func TestTextHintsWithoutScreensUseDefaults(t *testing.T) {
	r := newHintRegion(image.Rect(0, 0, 100, 50), nil, "  my-panel ")
	h := r.TextHints()
	if h.PixelWidth != 100 || h.PixelHeight != 50 {
		t.Fatalf("size %dx%d", h.PixelWidth, h.PixelHeight)
	}
	if h.PanelProduct != "my-panel" {
		t.Errorf("PanelProduct = %q, want trimmed", h.PanelProduct)
	}
	if h.ScreenName != "" {
		t.Errorf("ScreenName = %q with no screens", h.ScreenName)
	}
	if b := h.Baseline(); b.GlyphAdvance <= 0 || b.RowHeight <= 0 {
		t.Errorf("glyph metrics unset: %+v", b)
	}
}

func TestTextHintsUseContainingScreensProviderAndOverrideSize(t *testing.T) {
	called := 0
	left := func() textlayout.TextHints {
		called++
		return textlayout.TextHints{
			PixelWidth: 999, PixelHeight: 999, // must be replaced with the region's size
			SupportsVerticalScroll: false, SupportsHorizontalScroll: true,
		}
	}
	r := newHintRegion(image.Rect(10, 5, 60, 30), twoScreens(left), "p")
	h := r.TextHints()

	if called != 1 {
		t.Fatalf("provider called %d times, want 1", called)
	}
	if h.PixelWidth != 50 || h.PixelHeight != 25 {
		t.Errorf("size %dx%d, want the region's 50x25", h.PixelWidth, h.PixelHeight)
	}
	if h.SupportsVerticalScroll || !h.SupportsHorizontalScroll {
		t.Errorf("hardware capability flags not taken from the screen: %+v", h)
	}
	if h.PPI != 200 {
		t.Errorf("PPI = %v, want the screen's 200", h.PPI)
	}
	if h.ScreenName != "left" {
		t.Errorf("ScreenName = %q, want left on a multi-screen panel", h.ScreenName)
	}
}

func TestTextHintsOnlyConsultTheContainingScreen(t *testing.T) {
	called := false
	left := func() textlayout.TextHints { called = true; return textlayout.TextHints{} }
	r := newHintRegion(image.Rect(120, 0, 180, 50), twoScreens(left), "p")
	if called {
		t.Fatal("the left screen's provider was consulted for a region that lies on the right screen")
	}
	h := r.TextHints()
	if h.ScreenName != "right" {
		t.Errorf("ScreenName = %q, want right", h.ScreenName)
	}
	if h.PPI != 150 {
		t.Errorf("PPI = %v, want the panel's 150 when the screen declares none", h.PPI)
	}
}

func TestTextHintsForRegionSpanningScreensAreConservative(t *testing.T) {
	left := func() textlayout.TextHints {
		return textlayout.TextHints{SupportsVerticalScroll: false, SupportsHorizontalScroll: false}
	}
	r := newHintRegion(image.Rect(50, 0, 150, 50), twoScreens(left), "p")
	h := r.TextHints()
	if !h.SupportsVerticalScroll || !h.SupportsHorizontalScroll || !h.SupportsAutoScroll {
		t.Errorf("spanning region must assume full scroll capability: %+v", h)
	}
	if h.ScreenName != "" {
		t.Errorf("ScreenName = %q for a region on no single screen", h.ScreenName)
	}
	if h.PPI != 150 {
		t.Errorf("PPI = %v, want panel 150 (screen PPI must not apply)", h.PPI)
	}
	if h.PixelWidth != 100 || h.PixelHeight != 50 {
		t.Errorf("size %dx%d", h.PixelWidth, h.PixelHeight)
	}
}

func TestTextHintsForRegionOverlappingNoScreenFallBackToDefaults(t *testing.T) {
	screens := []ScreenPosition{{Index: 0, Name: "only", Bounds: image.Rect(500, 500, 600, 600)}}
	r := newHintRegion(image.Rect(0, 0, 40, 20), screens, "p")
	h := r.TextHints()
	if h.PixelWidth != 40 || h.PixelHeight != 20 || h.PanelProduct != "p" {
		t.Fatalf("hints = %+v", h)
	}
}

func TestSingleScreenPanelNeverSetsScreenName(t *testing.T) {
	screens := []ScreenPosition{{Index: 0, Name: "only", Bounds: image.Rect(0, 0, 200, 50)}}
	r := newHintRegion(image.Rect(0, 0, 100, 50), screens, "p")
	if got := r.TextHints().ScreenName; got != "" {
		t.Fatalf("ScreenName = %q on a single-screen panel", got)
	}
}

// A region's hints carry a catalog built for the region's own size, and its
// baseline metrics are the catalog's normal tier (Req 2.3).
func TestTextHintsCatalogIsTheRegions(t *testing.T) {
	screens := []ScreenPosition{{Index: 0, Name: "only", Bounds: image.Rect(0, 0, 200, 50)}}
	r := newHintRegion(image.Rect(0, 0, 100, 50), screens, "p")
	h := r.TextHints()
	if h.Catalog.PixelWidth() != 100 || h.Catalog.PixelHeight() != 50 {
		t.Fatalf("catalog built for %dx%d, want the region's 100x50", h.Catalog.PixelWidth(), h.Catalog.PixelHeight())
	}
	b, normal := h.Baseline(), h.Catalog.Entry(tiercatalog.TierNormal)
	if b.GlyphAdvance != normal.GlyphAdvance || b.RowHeight != normal.RowHeight {
		t.Errorf("baseline %+v is not the catalog's normal tier %+v", b, normal)
	}
}

func TestResolveBuildsNoCatalogForAnInvalidSize(t *testing.T) {
	h := textlayout.Resolve(textlayout.HintSpec{Width: 0, Height: 10, Base: textlayout.DefaultBase()})
	if h.Catalog.PixelWidth() != 0 {
		t.Error("a catalog was built for an invalid size")
	}
}
