package displaymode

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/display/style"
)

func TestRegisteredStyleNamesCount(t *testing.T) {
	names := registeredStyleNames()
	// 24 per-resolution text-only styles + 1 text+graphics example.
	if len(names) != 25 {
		t.Fatalf("registeredStyleNames() returned %d entries, want 25", len(names))
	}
}

func TestCatalogDescribe(t *testing.T) {
	def, ok := catalog.Describe("displaymode")
	if !ok {
		t.Fatal("catalog.Describe(\"displaymode\") returned false")
	}
	if def.ID != "displaymode" {
		t.Fatalf("ID=%q, want \"displaymode\"", def.ID)
	}
	if def.Title != "Display Mode Template" {
		t.Fatalf("Title=%q, want \"Display Mode Template\"", def.Title)
	}
	if def.Order != 999 {
		t.Fatalf("Order=%d, want 999", def.Order)
	}
	if len(def.Options) == 0 {
		t.Fatal("no options registered")
	}
	if def.Options[0].Key != "substyle" {
		t.Fatalf("Options[0].Key=%q, want \"substyle\"", def.Options[0].Key)
	}
}

func TestHandleCommandQuery(t *testing.T) {
	SetPolicy(DefaultPolicy())
	result := policy.Handle(nil)
	// The mode's own keys come first; cmdutil appends the framework's universal
	// keys (wallpaper/border) after them, which this mode does not own.
	want := "OK displaymode substyle="
	if result != want && !strings.HasPrefix(result, want+" ") {
		t.Fatalf("policy.Handle(nil)=%q, want %q", result, want)
	}
}

func TestHandleCommandSetSubstyle(t *testing.T) {
	SetPolicy(DefaultPolicy())
	result := policy.Handle([]string{"substyle=graphics"})
	if strings.HasPrefix(result, "ERR") {
		t.Fatalf("HandleCommand rejected valid substyle: %s", result)
	}
	if GetPolicy().Substyle != "graphics" {
		t.Fatalf("policy substyle=%q after setting graphics", GetPolicy().Substyle)
	}
}

func TestHandleCommandRejectsStyleName(t *testing.T) {
	SetPolicy(DefaultPolicy())
	if result := policy.Handle([]string{"substyle=color-fast-240x240"}); !strings.HasPrefix(result, "ERR") {
		t.Fatalf("HandleCommand accepted a concrete style name as a substyle: %s", result)
	}
}

func TestSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "displaymode", templateRegistry)
}

func TestNextStyleActionAdvancesSubstyle(t *testing.T) {
	t.Cleanup(func() { SetPolicy(DefaultPolicy()) })
	subs := templateRegistry.Substyles()
	if len(subs) < 2 {
		t.Skip("the template needs two sub-styles to step between")
	}
	SetPolicy(Policy{Substyle: subs[0]})
	actor{}.Invoke(policykit.NextStyle.ID)
	if got := GetPolicy().Substyle; got != subs[1] {
		t.Fatalf("substyle after next_style = %q, want %q", got, subs[1])
	}
}

func TestTwo800x480StylesDistinct(t *testing.T) {
	color800 := templateRegistry.Lookup("color-fast-800x480")
	monoSlow800 := templateRegistry.Lookup("mono-slow-800x480")
	if color800 == nil || monoSlow800 == nil {
		t.Fatal("one of the 800x480 styles is nil")
	}
	if color800.ID().Name() == monoSlow800.ID().Name() {
		t.Fatal("800x480 styles have same name")
	}
	colorReqs := color800.Requirements()
	slowReqs := monoSlow800.Requirements()
	if colorReqs.Capability == slowReqs.Capability {
		t.Fatal("800x480 styles have same Capability")
	}
}

func TestGrayscaleFastStyleCount(t *testing.T) {
	names := registeredStyleNames()
	count := 0
	for _, n := range names {
		if strings.HasPrefix(n, "grayscale-fast-") {
			count++
		}
	}
	if count != 7 {
		t.Fatalf("grayscale-fast style count=%d, want 7", count)
	}
}

func TestGrayscaleFastStyleDimensionsMatchColor(t *testing.T) {
	styles := templateRegistry.Enumerate()
	for _, s := range styles {
		name := s.ID().Name()
		if !strings.HasPrefix(name, "grayscale-fast-") {
			continue
		}
		// Find corresponding color style. Both carry the full capability prefix
		// (color-fast-/grayscale-fast-) per the six-class naming convention.
		colorName := "color-fast-" + strings.TrimPrefix(name, "grayscale-fast-")
		colorStyle := templateRegistry.Lookup(colorName)
		if colorStyle == nil {
			t.Fatalf("grayscale-fast style %q has no matching color style %q", name, colorName)
		}
		dreqs := s.Requirements()
		creqs := colorStyle.Requirements()
		if dreqs.MinWidth != creqs.MinWidth || dreqs.MinHeight != creqs.MinHeight {
			t.Fatalf("grayscale-fast %q dimensions (%dx%d) != color %q (%dx%d)",
				name, dreqs.MinWidth, dreqs.MinHeight,
				colorName, creqs.MinWidth, creqs.MinHeight)
		}
	}
}

func TestGrayscaleFastStylesNoColorNoRapid(t *testing.T) {
	styles := templateRegistry.Enumerate()
	for _, s := range styles {
		if !strings.HasPrefix(s.ID().Name(), "grayscale-fast-") {
			continue
		}
		reqs := s.Requirements()
		if reqs.Capability >= style.ColorSlow {
			t.Fatalf("grayscale-fast style %q has Capability >= ColorSlow (%v)", s.ID().Name(), reqs.Capability)
		}
	}
}
