package attract_waveform

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_waveform/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// A panel of a few pixels sweeps a little slower.
func TestUltraLowResCapsSpeed(t *testing.T) {
	p := source.Policy{Speed: 1.3, Traces: 4, Persistence: 0.8, Amplitude: 0.9}
	if got := speed(p, textlayout.TextHints{PixelWidth: 16, PixelHeight: 8}); got > 0.85 {
		t.Fatalf("16x8 speed = %v, want at most 0.85", got)
	}
}
