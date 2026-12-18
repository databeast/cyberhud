package region

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// A region spanning several screens draws for the least capable of them, and a
// region on one screen with no hint provider takes that screen's capability
// (Requirements 1.6 and 1.10).
func TestRegionCapabilityFromScreens(t *testing.T) {
	left := ScreenPosition{Index: 0, Name: "left", Bounds: image.Rect(0, 0, 100, 50), Capability: panelcap.ColorFast}
	right := ScreenPosition{Index: 1, Name: "right", Bounds: image.Rect(100, 0, 200, 50), Capability: panelcap.GrayscaleSlow}
	screens := []ScreenPosition{left, right}

	cases := []struct {
		name   string
		bounds image.Rectangle
		want   panelcap.Capability
	}{
		{"left screen only", image.Rect(0, 0, 100, 50), panelcap.ColorFast},
		{"right screen only", image.Rect(100, 0, 200, 50), panelcap.GrayscaleSlow},
		{"spanning both", image.Rect(50, 0, 150, 50), panelcap.GrayscaleSlow},
	}
	for _, tc := range cases {
		r := NewRegionWithScreens("r", tc.bounds, surface.New(tc.bounds), screens, "", 0, 0)
		if got := r.TextHints().Capability; got != tc.want {
			t.Errorf("%s: capability = %v, want %v", tc.name, got, tc.want)
		}
	}
}
