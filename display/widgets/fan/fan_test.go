package fan

import (
	"image"
	"image/color"
	"testing"
)

func cfg(angle float64) Config {
	return Config{
		Bounds:     image.Rect(10, 20, 42, 52),
		Angle:      angle,
		Foreground: color.RGBA{R: 255, G: 255, B: 255, A: 255},
	}
}

func TestRenderNilWhenTooSmall(t *testing.T) {
	for _, r := range []image.Rectangle{{}, image.Rect(0, 0, 4, 40), image.Rect(0, 0, 40, 4)} {
		c := cfg(0)
		c.Bounds = r
		if Render(c) != nil {
			t.Errorf("Render with bounds %v = non-nil, want nil", r)
		}
	}
}

func TestRenderFillsBoundsAtItsOrigin(t *testing.T) {
	s := Render(cfg(0))
	if s == nil {
		t.Fatal("Render = nil")
	}
	if got := s.Image.Bounds().Size(); got != image.Pt(32, 32) {
		t.Errorf("image size = %v, want 32x32", got)
	}
	if got := s.Place.Rect.Min; got != image.Pt(10, 20) {
		t.Errorf("placed at %v, want (10,20)", got)
	}
}

func TestRenderIsPremultiplied(t *testing.T) {
	img := Render(cfg(0.7)).Image
	for i := 0; i < len(img.Pix); i += 4 {
		a := img.Pix[i+3]
		if img.Pix[i] > a || img.Pix[i+1] > a || img.Pix[i+2] > a {
			t.Fatalf("pixel %d has a channel above its alpha %d", i/4, a)
		}
	}
}

// The blades turn with Angle, and a whole blade spacing later the fan looks
// the same as at rest.
func TestRenderAngleTurnsBlades(t *testing.T) {
	rest := Render(cfg(0)).Image.Pix
	turned := Render(cfg(0.4)).Image.Pix
	if string(rest) == string(turned) {
		t.Error("a turned fan renders the same as one at rest")
	}
}
