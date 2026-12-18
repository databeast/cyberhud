package attract_plasma

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_plasma/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// A panel of a few pixels morphs the plasma a little slower.
func TestUltraLowResCapsSpeed(t *testing.T) {
	p := source.Policy{Speed: 1, BlobScale: 1.4, CycleRate: 1.7}
	if got := speed(p, textlayout.TextHints{PixelWidth: 16, PixelHeight: 8}); got > 0.8 {
		t.Fatalf("16x8 speed = %v, want at most 0.8", got)
	}
	if got := speed(p, textlayout.TextHints{PixelWidth: 240, PixelHeight: 240}); got != 1 {
		t.Fatalf("240x240 speed = %v, want the policy's 1", got)
	}
}
