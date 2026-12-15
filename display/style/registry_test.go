package style_test

import (
	"io"
	"log"
	"reflect"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// fakeStyle is a Style whose fitness is fixed, or computed from its
// requirements when eval is set.
type fakeStyle struct {
	name string
	reqs style.SurfaceRequirements
	fit  style.Fitness
	eval bool
}

func (f fakeStyle) Name() string                            { return f.name }
func (f fakeStyle) Requirements() style.SurfaceRequirements { return f.reqs }
func (f fakeStyle) Supports(h textlayout.TextHints) style.Fitness {
	if f.eval {
		return style.EvaluateFitness(f.reqs, h)
	}
	return f.fit
}
func (f fakeStyle) Build(_ any, _ mockPolicy, _ style.StyleContext) style.ViewData {
	return style.ViewData{Items: []string{f.name}}
}

type anyReg = *style.StyleRegistry[any, mockPolicy]

func newReg(styles ...fakeStyle) anyReg {
	list := make([]style.Style[any, mockPolicy], len(styles))
	for i, s := range styles {
		list[i] = s
	}
	return style.NewRegistry[any, mockPolicy](list...)
}

func quiet(t *testing.T) {
	t.Helper()
	prev := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(prev) })
}

func TestNewRegistryRequiresAStyle(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("an empty registry must panic: every mode needs a fallback style")
		}
	}()
	style.NewRegistry[any, mockPolicy]()
}

func TestRegistryNamesKeepRegistrationOrderAndOriginalCase(t *testing.T) {
	r := newReg(fakeStyle{name: "Zeta"}, fakeStyle{name: "alpha"}, fakeStyle{name: "Mid"})
	if got, want := r.RegisteredNames(), []string{"Zeta", "alpha", "Mid"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("RegisteredNames = %v, want %v", got, want)
	}
	enum := r.Enumerate()
	if len(enum) != 3 || enum[0].Name() != "Zeta" {
		t.Fatalf("Enumerate = %v", enum)
	}
	enum[0] = nil
	if r.Enumerate()[0] == nil {
		t.Error("Enumerate exposes the registry's own slice")
	}
}

func TestRegistryDuplicateNamesFirstWins(t *testing.T) {
	r := newReg(
		fakeStyle{name: "Clock", fit: 1},
		fakeStyle{name: " clock ", fit: 2},
		fakeStyle{name: "other"},
	)
	if got := r.RegisteredNames(); !reflect.DeepEqual(got, []string{"Clock", "other"}) {
		t.Fatalf("names = %v, want the second clock dropped", got)
	}
	if got := r.Lookup("CLOCK").Supports(textlayout.TextHints{}); got != 1 {
		t.Fatalf("Lookup returned the later duplicate (fitness %d)", got)
	}
}

func TestRegistryLookupAndNormalize(t *testing.T) {
	r := newReg(fakeStyle{name: "Color-Fast-240x320"}, fakeStyle{name: "mono"})

	for _, in := range []string{"color-fast-240x320", "  COLOR-FAST-240X320\t"} {
		if s := r.Lookup(in); s == nil || s.Name() != "Color-Fast-240x320" {
			t.Errorf("Lookup(%q) = %v", in, s)
		}
		if got := r.Normalize(in); got != "Color-Fast-240x320" {
			t.Errorf("Normalize(%q) = %q, want the registered name", in, got)
		}
	}
	for _, in := range []string{"", "   ", "nope", "mono2"} {
		if s := r.Lookup(in); s != nil {
			t.Errorf("Lookup(%q) = %v, want nil", in, s)
		}
		if got := r.Normalize(in); got != "" {
			t.Errorf("Normalize(%q) = %q, want empty for an unknown style", in, got)
		}
	}
}

func TestRegistryCycleWrapsInBothDirections(t *testing.T) {
	r := newReg(fakeStyle{name: "a"}, fakeStyle{name: "b"}, fakeStyle{name: "c"})
	h := textlayout.TextHints{}
	cases := []struct {
		cur   string
		delta int
		want  string
	}{
		{"a", 1, "b"}, {"c", 1, "a"}, {"a", -1, "c"}, {"B", 0, "b"},
		{" c ", 4, "a"}, {"a", -7, "c"}, {"b", 300, "b"}, {"b", -300, "b"},
	}
	for _, tc := range cases {
		if got := r.Cycle(tc.cur, tc.delta, h).Name(); got != tc.want {
			t.Errorf("Cycle(%q,%d) = %q, want %q", tc.cur, tc.delta, got, tc.want)
		}
	}
}

func TestRegistryCycleFromUnknownStartsAtBestFit(t *testing.T) {
	r := newReg(
		fakeStyle{name: "low", fit: 100},
		fakeStyle{name: "best", fit: 3000},
		fakeStyle{name: "high", fit: 2000},
	)
	h := textlayout.TextHints{}
	if got := r.Cycle("missing", 0, h).Name(); got != "best" {
		t.Errorf("delta 0 from unknown = %q, want the best fit", got)
	}
	if got := r.Cycle("missing", 1, h).Name(); got != "high" {
		t.Errorf("delta +1 from unknown = %q, want the style after the best fit", got)
	}
	if got := r.Cycle("", -1, h).Name(); got != "low" {
		t.Errorf("delta -1 from empty = %q, want the style before the best fit", got)
	}
}

// aliasProduct returns a product name no other test uses, since the alias
// table is process-wide.
func aliasProduct(t *testing.T) string {
	t.Helper()
	return "styletest-" + strings.ToLower(strings.ReplaceAll(t.Name(), "/", "-"))
}

func TestAliasRegistrationNormalizesAndLooksUp(t *testing.T) {
	p := aliasProduct(t)
	style.RegisterAlias("  "+strings.ToUpper(p)+" ", " Clock ", "  Color-Fast ")

	for _, tc := range []struct{ product, mode string }{
		{p, "clock"}, {strings.ToUpper(p), "CLOCK"}, {" " + p + " ", " clock "},
	} {
		got, ok := style.Lookup(tc.product, tc.mode)
		if !ok || got != "color-fast" {
			t.Errorf("Lookup(%q,%q) = %q, %v; want color-fast", tc.product, tc.mode, got, ok)
		}
	}
	for _, miss := range [][2]string{{p, "wifi"}, {p + "x", "clock"}, {"", "clock"}, {p, ""}, {"  ", "  "}} {
		if got, ok := style.Lookup(miss[0], miss[1]); ok || got != "" {
			t.Errorf("Lookup(%q,%q) = %q, %v; want a miss", miss[0], miss[1], got, ok)
		}
	}
}

func TestAliasRegistrationIgnoresBlankPartsAndKeepsFirst(t *testing.T) {
	p := aliasProduct(t)
	style.RegisterAlias("", "clock", "x")
	style.RegisterAlias(p, "", "x")
	style.RegisterAlias(p, "clock", "   ")
	if got := style.AliasesForProduct(p); got != nil {
		t.Fatalf("blank parts registered %v", got)
	}

	style.RegisterAlias(p, "clock", "first")
	style.RegisterAlias(p, "CLOCK", "second")
	if got, _ := style.Lookup(p, "clock"); got != "first" {
		t.Fatalf("alias = %q, want the first registration to stand", got)
	}
}

func TestRegisterAliasesIsDeterministicWhenKeysCollideAfterNormalizing(t *testing.T) {
	var results []string
	for i := 0; i < 30; i++ {
		p := aliasProduct(t) + "-" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		style.RegisterAliases(p, map[string]string{"CLOCK": "upper", "clock": "lower", " Clock ": "spaced"})
		got, _ := style.Lookup(p, "clock")
		results = append(results, got)
	}
	for _, r := range results {
		if r != results[0] {
			t.Fatalf("outcome depends on map iteration order: %v", results)
		}
	}
}

func TestRegisterAliasesAndAliasesForProduct(t *testing.T) {
	p := aliasProduct(t)
	style.RegisterAliases(p, map[string]string{"menu": "m", "Clock": "c", "dashboard": "d"})
	style.RegisterAlias(p+"/left", "clock", "compound-only")
	style.RegisterAlias(p+"2", "clock", "other-product")

	got := style.AliasesForProduct(" " + strings.ToUpper(p) + " ")
	want := []style.AliasEntry{
		{Mode: "clock", Style: "c"},
		{Mode: "dashboard", Style: "d"},
		{Mode: "menu", Style: "m"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AliasesForProduct = %v, want %v (sorted by mode, this product only)", got, want)
	}
	for _, none := range []string{"", "   ", p + "-unregistered"} {
		if got := style.AliasesForProduct(none); got != nil {
			t.Errorf("AliasesForProduct(%q) = %v, want nil", none, got)
		}
	}
}

func TestLookupCompoundPrefersScreenSpecificAlias(t *testing.T) {
	p := aliasProduct(t)
	style.RegisterAlias(p, "clock", "panel-wide")
	style.RegisterAlias(p+"/left", "clock", "left-only")

	cases := []struct{ screen, mode, want string }{
		{"left", "clock", "left-only"},
		{" LEFT ", "CLOCK", "left-only"},
		{"right", "clock", "panel-wide"}, // no right-specific alias: falls back to the product
		{"", "clock", "panel-wide"},
	}
	for _, tc := range cases {
		got, ok := style.LookupCompound(p, tc.screen, tc.mode)
		if !ok || got != tc.want {
			t.Errorf("LookupCompound(%q,%q) = %q, %v; want %q", tc.screen, tc.mode, got, ok, tc.want)
		}
	}
	for _, miss := range [][3]string{{"", "left", "clock"}, {p, "left", ""}, {p, "left", "wifi"}} {
		if got, ok := style.LookupCompound(miss[0], miss[1], miss[2]); ok {
			t.Errorf("LookupCompound(%q,%q,%q) = %q, want a miss", miss[0], miss[1], miss[2], got)
		}
	}
}

func TestResolveStylePrecedence(t *testing.T) {
	quiet(t)
	p := aliasProduct(t)
	// Every style fits (an alias is only used for a style that fits); the
	// alias must still win over a fitter style.
	r := newReg(
		fakeStyle{name: "plain", fit: style.Full + 100},
		fakeStyle{name: "aliased", fit: style.Full + 200},
		fakeStyle{name: "configured", fit: style.Full + 300},
		fakeStyle{name: "fittest", fit: style.Optimal + 900},
	)
	style.RegisterAlias(p, "clock", "aliased")
	style.RegisterAlias(p+"/left", "clock", "plain")
	hints := textlayout.TextHints{PanelProduct: p}

	cases := []struct {
		name       string
		hints      textlayout.TextHints
		configured string
		wantStyle  string
		wantReason string
	}{
		{"a chosen sub-style wins over alias and fitness", hints, " Configured ", "configured", "substyle"},
		{"an unknown sub-style falls to alias", hints, "nope", "aliased", "alias"},
		{"no configured uses the alias", hints, "", "aliased", "alias"},
		{"screen alias beats product alias", textlayout.TextHints{PanelProduct: p, ScreenName: "left"}, "", "plain", "alias"},
		{"no alias for the mode falls to fitness", hints, "", "fittest", "fitness"},
		{"no product falls to fitness", textlayout.TextHints{}, "nope", "fittest", "fitness"},
	}
	for _, tc := range cases {
		mode := "clock"
		if tc.name == "no alias for the mode falls to fitness" {
			mode = "wifi"
		}
		s, reason := style.ResolveStyle(r, tc.hints, mode, tc.configured)
		if s.Name() != tc.wantStyle || reason != tc.wantReason {
			t.Errorf("%s: got (%s, %s), want (%s, %s)", tc.name, s.Name(), reason, tc.wantStyle, tc.wantReason)
		}
	}
}

// An alias names a style for a whole screen of the product. A smaller region
// of that screen that the style does not fit gets the fitness pick instead.
func TestResolveStyleSkipsAliasThatDoesNotFitTheRegion(t *testing.T) {
	quiet(t)
	p := aliasProduct(t)
	r := newReg(
		fakeStyle{name: "small", eval: true, reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 120}},
		fakeStyle{name: "full-screen", eval: true, reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240}},
	)
	style.RegisterAlias(p, "wifi", "full-screen")

	screen := textlayout.TextHints{PanelProduct: p, PixelWidth: 320, PixelHeight: 240}
	if s, reason := style.ResolveStyle(r, screen, "wifi", ""); s.Name() != "full-screen" || reason != "alias" {
		t.Errorf("whole screen: got (%s, %s), want (full-screen, alias)", s.Name(), reason)
	}
	region := textlayout.TextHints{PanelProduct: p, PixelWidth: 160, PixelHeight: 120}
	if s, reason := style.ResolveStyle(r, region, "wifi", ""); s.Name() != "small" || reason != "fitness" {
		t.Errorf("160x120 region: got (%s, %s), want (small, fitness)", s.Name(), reason)
	}
}

func TestResolveStyleFallsBackToFitnessWhenAliasTargetIsNotRegistered(t *testing.T) {
	quiet(t)
	p := aliasProduct(t)
	r := newReg(fakeStyle{name: "a", fit: 1}, fakeStyle{name: "b", fit: 2})
	style.RegisterAlias(p, "clock", "ghost-style")

	s, reason := style.ResolveStyle(r, textlayout.TextHints{PanelProduct: p}, "clock", "")
	if s.Name() != "b" || reason != "fitness" {
		t.Fatalf("got (%s, %s), want the fitness pick", s.Name(), reason)
	}
}

func TestResolveStyleFitnessTieGoesToFirstRegistered(t *testing.T) {
	r := newReg(fakeStyle{name: "first", fit: 500}, fakeStyle{name: "second", fit: 500}, fakeStyle{name: "third", fit: 400})
	s, reason := style.ResolveStyle(r, textlayout.TextHints{}, "clock", "")
	if s.Name() != "first" || reason != "fitness" {
		t.Fatalf("got (%s, %s)", s.Name(), reason)
	}
}

func TestResolveStyleFitnessUsesTheRealEvaluator(t *testing.T) {
	r := newReg(
		fakeStyle{name: "mono", eval: true, reqs: style.SurfaceRequirements{Capability: style.MonoFast}},
		fakeStyle{name: "color", eval: true, reqs: style.SurfaceRequirements{Capability: style.ColorFast}},
	)
	color := textlayout.TextHints{PixelWidth: 240, PixelHeight: 240, Capability: int(style.ColorFast)}
	mono := textlayout.TextHints{PixelWidth: 128, PixelHeight: 64, Capability: int(style.MonoFast)}

	if s, _ := style.ResolveStyle(r, color, "clock", ""); s.Name() != "color" {
		t.Errorf("color panel got %s", s.Name())
	}
	if s, _ := style.ResolveStyle(r, mono, "clock", ""); s.Name() != "mono" {
		t.Errorf("mono panel got %s (a color style cannot render there)", s.Name())
	}
}

func TestReportForCarriesCapabilityGap(t *testing.T) {
	s := fakeStyle{name: "mono", reqs: style.SurfaceRequirements{Capability: style.MonoFast}}
	hints := textlayout.TextHints{Capability: int(style.ColorFast)}

	rep := style.ReportFor[any, mockPolicy](s, "alias", hints)
	if rep.Name != "mono" || rep.Reason != "alias" || !rep.HasCapInfo {
		t.Fatalf("report = %+v", rep)
	}
	if rep.PanelCap != style.ColorFast || rep.StyleCap != style.MonoFast {
		t.Errorf("caps = %v / %v", rep.PanelCap, rep.StyleCap)
	}
	if rep.CapGap() != int(style.ColorFast-style.MonoFast) {
		t.Errorf("CapGap = %d", rep.CapGap())
	}
}
