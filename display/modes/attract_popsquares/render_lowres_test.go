package attract_popsquares

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_popsquares/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// A panel of a few pixels runs the grid a little slower, to stay calm.
func TestUltraLowResCapsSpeed(t *testing.T) {
	p := source.Policy{Speed: 2.0, PopRate: 0.9, GridScale: 0.5}
	if got := speed(p, textlayout.TextHints{PixelWidth: 16, PixelHeight: 8}); got > 0.8 {
		t.Fatalf("16x8 speed = %v, want at most 0.8", got)
	}
	if got := speed(p, textlayout.TextHints{PixelWidth: 320, PixelHeight: 240}); got != 2 {
		t.Fatalf("320x240 speed = %v, want the policy's 2", got)
	}
}
