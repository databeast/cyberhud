package style_test

import (
	"io"
	"log"
	"reflect"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// fakeStyle is a Style whose fitness is fixed, or computed from its
// requirements when eval is set.
type fakeStyle struct {
	id   style.ID
	reqs style.SurfaceRequirements
	fit  style.Fitness
	eval bool
}

func (f fakeStyle) ID() style.ID                            { return f.id }
func (f fakeStyle) Requirements() style.SurfaceRequirements { return f.reqs }
func (f fakeStyle) Supports(h textlayout.TextHints) style.Fitness {
	if f.eval {
		return style.EvaluateFitness(f.reqs, h)
	}
	return f.fit
}
func (f fakeStyle) Build(_ any, _ style.StyleContext) style.ViewData {
	return style.PlainText(f.id.Name())
}

// named is a named style with a fixed fitness.
func named(name string, fit style.Fitness) fakeStyle {
	return fakeStyle{id: style.ID{Named: name}, fit: fit}
}

// grid is a panel-grid style with the requirements its identity states, so
// it passes the registry's name audit; its fitness comes from the evaluator.
func grid(c style.Capability, w, h int) fakeStyle {
	id := style.ID{Cap: c, W: w, H: h}
	return fakeStyle{id: id, reqs: id.Requirements(), eval: true}
}

func newReg(styles ...fakeStyle) *style.Registry[any] {
	list := make([]style.Style[any], len(styles))
	for i, s := range styles {
		list[i] = s
	}
	return style.NewRegistry[any](list...)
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
	style.NewRegistry[any]()
}

func TestRegistryNamesKeepRegistrationOrderAndOriginalCase(t *testing.T) {
	r := newReg(named("Zeta", 0), named("alpha", 0), named("Mid", 0))
	if got, want := r.RegisteredNames(), []string{"Zeta", "alpha", "Mid"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("RegisteredNames = %v, want %v", got, want)
	}
	enum := r.Enumerate()
	if len(enum) != 3 || enum[0].ID().Name() != "Zeta" {
		t.Fatalf("Enumerate = %v", enum)
	}
	enum[0] = nil
	if r.Enumerate()[0] == nil {
		t.Error("Enumerate exposes the registry's own slice")
	}
}

func TestRegistryLookupAndNormalize(t *testing.T) {
	r := newReg(grid(style.ColorFast, 240, 320), named("mono", 0))

	for _, in := range []string{"color-fast-240x320", "  COLOR-FAST-240X320\t"} {
		if s := r.Lookup(in); s == nil || s.ID().Name() != "color-fast-240x320" {
			t.Errorf("Lookup(%q) = %v", in, s)
		}
		if got := r.Normalize(in); got != "color-fast-240x320" {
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

func TestRegistrySubstylesInRegistrationOrder(t *testing.T) {
	r := newReg(
		grid(style.ColorFast, 240, 240),
		fakeStyle{id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "odometer"}, reqs: style.ID{Cap: style.ColorFast, W: 240, H: 240}.Requirements()},
		named("Framed", 0),
		fakeStyle{id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "odometer"}, reqs: style.ID{Cap: style.ColorFast, W: 320, H: 240}.Requirements()},
	)
	if got, want := r.Substyles(), []string{"odometer", "framed"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Substyles = %v, want %v", got, want)
	}
	if got := r.NormalizeSubstyle("  ODOMETER "); got != "odometer" {
		t.Errorf("NormalizeSubstyle = %q, want odometer", got)
	}
	if got := r.NormalizeSubstyle("nope"); got != "" {
		t.Errorf("NormalizeSubstyle(nope) = %q, want empty (automatic)", got)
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

func TestAliasRegistrationPanicsOnBlankPartsAndKeepsFirst(t *testing.T) {
	p := aliasProduct(t)
	for _, args := range [][3]string{{"", "clock", "x"}, {p, "", "x"}, {p, "clock", "   "}, {"/left", "clock", "x"}} {
		mustPanic(t, func() { style.RegisterAlias(args[0], args[1], args[2]) })
	}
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
		named("plain", style.Full+100),
		named("aliased", style.Full+200),
		named("configured", style.Full+300),
		named("fittest", style.Optimal+900),
	)
	style.RegisterAlias(p, "clock", "aliased")
	style.RegisterAlias(p+"/left", "clock", "plain")
	hints := textlayout.TextHints{PanelProduct: p, Capability: style.MonoSlow}

	cases := []struct {
		name       string
		hints      textlayout.TextHints
		mode       string
		substyle   string
		wantStyle  string
		wantReason string
	}{
		{"a chosen sub-style wins over alias and fitness", hints, "clock", " Configured ", "configured", "substyle"},
		{"an unknown sub-style falls to alias", hints, "clock", "nope", "aliased", "alias"},
		{"no sub-style uses the alias", hints, "clock", "", "aliased", "alias"},
		{"screen alias beats product alias", textlayout.TextHints{PanelProduct: p, ScreenName: "left", Capability: style.MonoSlow}, "clock", "", "plain", "alias"},
		{"no alias for the mode falls to fitness", hints, "wifi", "", "fittest", "fitness"},
		{"no product falls to fitness", textlayout.TextHints{Capability: style.MonoSlow}, "clock", "nope", "fittest", "fitness"},
	}
	for _, tc := range cases {
		res := style.ResolveStyle(r, tc.hints, modeid.ID(tc.mode), tc.substyle)
		if got := res.Style.ID().Name(); got != tc.wantStyle || res.Reason != tc.wantReason {
			t.Errorf("%s: got (%s, %s), want (%s, %s)", tc.name, got, res.Reason, tc.wantStyle, tc.wantReason)
		}
		if res.Report.Name != res.Style.ID().Name() || res.Report.Reason != res.Reason {
			t.Errorf("%s: report %+v disagrees with the pick", tc.name, res.Report)
		}
	}
}

// An alias names a style for a whole screen of the product. A smaller region
// of that screen that the style does not fit gets the fitness pick instead.
func TestResolveStyleSkipsAliasThatDoesNotFitTheRegion(t *testing.T) {
	quiet(t)
	p := aliasProduct(t)
	r := newReg(grid(style.MonoSlow, 160, 120), grid(style.MonoSlow, 320, 240))
	style.RegisterAlias(p, "wifi", "mono-slow-320x240")

	screen := textlayout.TextHints{PanelProduct: p, PixelWidth: 320, PixelHeight: 240, Capability: style.MonoSlow}
	if res := style.ResolveStyle(r, screen, "wifi", ""); res.Style.ID().Name() != "mono-slow-320x240" || res.Reason != "alias" {
		t.Errorf("whole screen: got (%s, %s), want (mono-slow-320x240, alias)", res.Style.ID().Name(), res.Reason)
	}
	region := textlayout.TextHints{PanelProduct: p, PixelWidth: 160, PixelHeight: 120, Capability: style.MonoSlow}
	if res := style.ResolveStyle(r, region, "wifi", ""); res.Style.ID().Name() != "mono-slow-160x120" || res.Reason != "fitness" {
		t.Errorf("160x120 region: got (%s, %s), want (mono-slow-160x120, fitness)", res.Style.ID().Name(), res.Reason)
	}
}

func TestResolveStyleFallsBackToFitnessWhenAliasTargetIsNotRegistered(t *testing.T) {
	quiet(t)
	p := aliasProduct(t)
	r := newReg(named("a", 1), named("b", 2))
	style.RegisterAlias(p, "clock", "ghost-style")

	res := style.ResolveStyle(r, textlayout.TextHints{PanelProduct: p, Capability: style.MonoSlow}, "clock", "")
	if res.Style.ID().Name() != "b" || res.Reason != "fitness" {
		t.Fatalf("got (%s, %s), want the fitness pick", res.Style.ID().Name(), res.Reason)
	}
}

func TestResolveStyleFitnessTieGoesToFirstRegistered(t *testing.T) {
	r := newReg(named("first", 500), named("second", 500), named("third", 400))
	res := style.ResolveStyle(r, textlayout.TextHints{Capability: style.MonoSlow}, "clock", "")
	if res.Style.ID().Name() != "first" || res.Reason != "fitness" {
		t.Fatalf("got (%s, %s)", res.Style.ID().Name(), res.Reason)
	}
}

// Hints with no capability describe no real region, so no style is right
// for them.
func TestResolveStyleRejectsHintsWithNoCapability(t *testing.T) {
	r := newReg(named("only", style.Full))
	msg := mustPanic(t, func() { style.ResolveStyle(r, textlayout.TextHints{PixelWidth: 128, PixelHeight: 64}, "clock", "") })
	if !strings.Contains(msg, `mode "clock"`) || !strings.Contains(msg, "no capability") {
		t.Errorf("panic %q does not name the mode and the missing capability", msg)
	}
}

func TestResolveStyleFitnessUsesTheRealEvaluator(t *testing.T) {
	r := newReg(grid(style.MonoFast, 128, 64), grid(style.ColorFast, 240, 240))
	color := textlayout.TextHints{PixelWidth: 240, PixelHeight: 240, Capability: style.ColorFast}
	mono := textlayout.TextHints{PixelWidth: 128, PixelHeight: 64, Capability: style.MonoFast}

	if res := style.ResolveStyle(r, color, "clock", ""); res.Style.ID().Name() != "color-fast-240x240" {
		t.Errorf("color panel got %s", res.Style.ID().Name())
	}
	if res := style.ResolveStyle(r, mono, "clock", ""); res.Style.ID().Name() != "mono-fast-128x64" {
		t.Errorf("mono panel got %s (a color style cannot render there)", res.Style.ID().Name())
	}
}

func TestResolveStyleReportCarriesCapabilityGap(t *testing.T) {
	r := newReg(grid(style.MonoFast, 128, 64))
	hints := textlayout.TextHints{PixelWidth: 128, PixelHeight: 64, Capability: style.ColorFast}

	rep := style.ResolveStyle(r, hints, "clock", "").Report
	if rep.Name != "mono-fast-128x64" || !rep.HasCapInfo {
		t.Fatalf("report = %+v", rep)
	}
	if rep.PanelCap != style.ColorFast || rep.StyleCap != style.MonoFast {
		t.Errorf("caps = %v / %v", rep.PanelCap, rep.StyleCap)
	}
	if rep.CapGap() != int(style.ColorFast-style.MonoFast) {
		t.Errorf("CapGap = %d", rep.CapGap())
	}
}
