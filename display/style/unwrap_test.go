package style_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// variantStyle is a style carrying a mode-specific optional method, the way
// pager sub-styles declare Presentation() and storage styles UsesRates().
type variantStyle struct{ fakeStyle }

func (variantStyle) Variant() string { return "typer" }

// TestResolvedStyleUnwrapsToDeclaredStyle pins that a mode can still reach its
// own style's optional methods through the wrapper ResolveStyle returns.
func TestResolvedStyleUnwrapsToDeclaredStyle(t *testing.T) {
	declared := variantStyle{fakeStyle{name: "mono-fast-128x64-typer", fit: style.Full}}
	reg := style.NewRegistry[any, mockPolicy](declared)

	s, _ := style.ResolveStyle(reg, textlayout.TextHints{}, "test", "mono-fast-128x64-typer")
	if s.Name() != declared.name {
		t.Fatalf("resolved %q, want %q", s.Name(), declared.name)
	}
	v, ok := style.Unwrap(s).(interface{ Variant() string })
	if !ok || v.Variant() != "typer" {
		t.Fatalf("Unwrap(ResolveStyle(...)) lost the declared style's optional method: %T", style.Unwrap(s))
	}
	if _, ok := style.Unwrap[any, mockPolicy](declared).(variantStyle); !ok {
		t.Fatal("Unwrap of an unwrapped style must return it unchanged")
	}
}
