package panelcap

import "testing"

func TestPredicates(t *testing.T) {
	cases := []struct {
		c     Capability
		name  string
		fast  bool
		mono  bool
		depth Depth
	}{
		{MonoSlow, "mono-slow", false, true, DepthMono1},
		{MonoFast, "mono-fast", true, true, DepthMono1},
		{GrayscaleSlow, "grayscale-slow", false, false, DepthGray},
		{GrayscaleFast, "grayscale-fast", true, false, DepthGray},
		{ColorSlow, "color-slow", false, false, DepthColor},
		{ColorFast, "color-fast", true, false, DepthColor},
	}
	for _, tc := range cases {
		if !tc.c.Valid() {
			t.Errorf("%v: Valid() = false", tc.c)
		}
		if got := tc.c.String(); got != tc.name {
			t.Errorf("%d: String() = %q, want %q", int(tc.c), got, tc.name)
		}
		if got := tc.c.Fast(); got != tc.fast {
			t.Errorf("%v: Fast() = %v, want %v", tc.c, got, tc.fast)
		}
		if got := tc.c.Mono(); got != tc.mono {
			t.Errorf("%v: Mono() = %v, want %v", tc.c, got, tc.mono)
		}
		if got := tc.c.Depth(); got != tc.depth {
			t.Errorf("%v: Depth() = %v, want %v", tc.c, got, tc.depth)
		}
		parsed, err := Parse(tc.name)
		if err != nil || parsed != tc.c {
			t.Errorf("Parse(%q) = %v, %v; want %v", tc.name, parsed, err, tc.c)
		}
	}
}

func TestInvalid(t *testing.T) {
	var zero Capability
	if zero != Unset || zero.Mono() || zero.Fast() {
		t.Errorf("zero value = %v (mono %v, fast %v), want unset, neither mono nor fast", zero, zero.Mono(), zero.Fast())
	}
	if got := zero.Or(MonoFast); got != MonoFast {
		t.Errorf("Unset.Or(MonoFast) = %v", got)
	}
	if got := ColorSlow.Or(MonoFast); got != ColorSlow {
		t.Errorf("ColorSlow.Or(MonoFast) = %v", got)
	}
	for _, c := range []Capability{Unset, -1, Max + 1} {
		if c.Valid() {
			t.Errorf("%d: Valid() = true", int(c))
		}
	}
	if _, err := Parse("bogus"); err == nil {
		t.Error("Parse(bogus) returned no error")
	}
}

func TestOrdering(t *testing.T) {
	if got := ColorFast.Distance(MonoSlow); got != Span() {
		t.Errorf("Distance across the range = %d, want Span() = %d", got, Span())
	}
	if got := MonoFast.Distance(GrayscaleFast); got != 2 {
		t.Errorf("MonoFast.Distance(GrayscaleFast) = %d, want 2", got)
	}
	if !ColorSlow.Satisfies(GrayscaleFast) || GrayscaleFast.Satisfies(ColorSlow) {
		t.Error("Satisfies does not follow the ordering")
	}
	if got := Lowest(ColorFast, GrayscaleSlow, MonoFast); got != MonoFast {
		t.Errorf("Lowest = %v, want mono-fast", got)
	}
	if got := Lowest(); got != Unset {
		t.Errorf("Lowest() = %v, want unset", got)
	}
	if got := Lowest(Unset, GrayscaleFast); got != GrayscaleFast {
		t.Errorf("Lowest(Unset, GrayscaleFast) = %v, want grayscale-fast", got)
	}
}
