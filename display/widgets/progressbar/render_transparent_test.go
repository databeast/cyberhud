package progressbar

import (
	"image"
	"image/color"
	"testing"
)

// Only the shape is painted: a ring's corners and hole, and a pie's corners,
// stay transparent, so a non-black track does not box the gauge in.
func TestRingPaintsOnlyTheAnnulus(t *testing.T) {
	fg := color.RGBA{R: 200, G: 100, B: 50, A: 255}
	bg := color.RGBA{R: 40, G: 40, B: 40, A: 255}
	sp := Render(Config{
		Style: Ring, Value: 0.5, Bounds: image.Rect(0, 0, 40, 40),
		Foreground: fg, Background: bg, Thickness: 6,
	})
	if sp == nil {
		t.Fatal("expected a sprite")
	}
	alpha := func(x, y int) uint32 { _, _, _, a := sp.Image.At(x, y).RGBA(); return a }

	for _, p := range [][2]int{{0, 0}, {39, 0}, {0, 39}, {39, 39}} {
		if alpha(p[0], p[1]) != 0 {
			t.Errorf("corner %v is painted", p)
		}
	}
	if alpha(20, 20) != 0 {
		t.Errorf("the hole is painted")
	}
	// The fill runs clockwise from 12 o'clock to 6 o'clock: 3 o'clock is
	// filled, 9 o'clock is the track.
	if got := sp.Image.At(37, 20); got != fg {
		t.Errorf("fill pixel %v, want %v", got, fg)
	}
	if got := sp.Image.At(2, 20); got != bg {
		t.Errorf("track pixel %v, want %v", got, bg)
	}
}

func TestPieLeavesItsCornersTransparent(t *testing.T) {
	sp := Render(Config{
		Style: Pie, Value: 0.25, Bounds: image.Rect(0, 0, 40, 40),
		Foreground: color.RGBA{R: 200, A: 255}, Background: color.RGBA{R: 40, G: 40, B: 40, A: 255},
	})
	if sp == nil {
		t.Fatal("expected a sprite")
	}
	if _, _, _, a := sp.Image.At(0, 0).RGBA(); a != 0 {
		t.Errorf("corner is painted")
	}
	// The unfilled part of the disc is still the track.
	if got := sp.Image.At(10, 20); got != (color.RGBA{R: 40, G: 40, B: 40, A: 255}) {
		t.Errorf("track pixel %v", got)
	}
}
