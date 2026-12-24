package waterfall

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

var (
	black = color.RGBA{0, 0, 0, 255}
	white = color.RGBA{255, 255, 255, 255}
)

func TestSignCoversConfig(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	signcheck.Covers(t, Config{
		Data:       [][]float64{{0.2, 0.8}, {0.5}},
		Bounds:     image.Rect(1, 2, 21, 12),
		Block:      2,
		Ramp:       []Stop{{0, c}, {1, c}},
		Threshold:  0.5,
		Foreground: c,
		Background: c,
	}, sign, nil)
}

func TestRenderTooSmallIsNil(t *testing.T) {
	if got := Render(Config{Bounds: image.Rect(0, 0, 3, 8), Block: 4}); got != nil {
		t.Fatalf("expected nil for bounds narrower than one block, got %v", got)
	}
}

// The newest moment is the right edge, the lowest bin the bottom, and an
// unfilled left edge stays background.
func TestRenderOrientation(t *testing.T) {
	sp := Render(Config{
		Data:   [][]float64{{1, 0}},
		Bounds: image.Rect(10, 20, 14, 22),
		Block:  1,
	})
	if sp == nil {
		t.Fatal("nil sprite")
	}
	if sp.Place.Rect.Min != image.Pt(10, 20) {
		t.Fatalf("place %v", sp.Place.Rect.Min)
	}
	// One moment in a four-column grid sits in the last column; bin 0 (value
	// 1) is the bottom row.
	if got := sp.Image.RGBAAt(3, 1); got != white {
		t.Errorf("bottom of newest column = %v, want white", got)
	}
	if got := sp.Image.RGBAAt(3, 0); got != black {
		t.Errorf("top of newest column = %v, want black", got)
	}
	if got := sp.Image.RGBAAt(0, 1); got != black {
		t.Errorf("empty left edge = %v, want black", got)
	}
}

func TestRenderThresholdIsBinary(t *testing.T) {
	sp := Render(Config{
		Data:      [][]float64{{0.3, 0.6}},
		Bounds:    image.Rect(0, 0, 1, 2),
		Threshold: 0.5,
	})
	if got := sp.Image.RGBAAt(0, 1); got != black {
		t.Errorf("below threshold = %v, want black", got)
	}
	if got := sp.Image.RGBAAt(0, 0); got != white {
		t.Errorf("over threshold = %v, want white", got)
	}
}
