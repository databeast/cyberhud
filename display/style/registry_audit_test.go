package style_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style"

	// Every mode and panel registers at init, and a registration mistake
	// panics there, so this package's tests only run when all are clean.
	_ "github.com/databeast/cyberhud/display/modes/all"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

// mustPanic runs f and returns its panic message, failing when f does not
// panic.
func mustPanic(t *testing.T, f func()) (msg string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("did not panic")
		}
		msg = fmt.Sprint(r)
	}()
	f()
	return ""
}

// TestRegistryAuditPanicsOnEachKind checks that each kind of registration
// mistake panics with a message naming it.
func TestRegistryAuditPanicsOnEachKind(t *testing.T) {
	cases := []struct {
		name string
		f    func()
		want string
	}{
		{"duplicate", func() {
			newReg(fakeStyle{id: style.ID{Named: "adaptive"}}, fakeStyle{id: style.ID{Named: " Adaptive "}})
		}, `style " Adaptive " is registered twice in one registry`},
		{"capability", func() {
			newReg(fakeStyle{id: style.ID{Named: "mono-fast-128x64"}, reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorFast}})
		}, `style "mono-fast-128x64" requires capability color-fast, but its name says mono-fast`},
		{"size", func() {
			newReg(fakeStyle{id: style.ID{Named: "mono-slow-200x100"}, reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.MonoSlow}})
		}, `style "mono-slow-200x100" requires 296x128, but its name says 200x100`},
		{"malformed", func() {
			newReg(fakeStyle{id: style.ID{Named: "grayscale-fast-wide"}})
		}, `style "grayscale-fast-wide" starts like a grid name but is not <cap>-<speed>-<W>x<H>[-variant]`},
		{"empty alias", func() {
			style.RegisterAlias("", "audit-mode", "color-fast-240x240")
		}, `alias with an empty argument: product "", mode "audit-mode", style "color-fast-240x240"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := mustPanic(t, tc.f); !strings.Contains(got, tc.want) {
				t.Errorf("panic %q, want it to contain %q", got, tc.want)
			}
		})
	}
}

// TestRegistryAcceptsGridAndNamedStyles checks that a grid name matching its
// requirements and a named style both register.
func TestRegistryAcceptsGridAndNamedStyles(t *testing.T) {
	r := newReg(
		fakeStyle{id: style.ID{Named: "color-fast-240x240"}, reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast}},
		fakeStyle{id: style.ID{Named: "adaptive"}},
	)
	if got := len(r.Enumerate()); got != 2 {
		t.Errorf("registered %d styles, want 2", got)
	}
}
