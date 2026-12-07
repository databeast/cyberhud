package surface

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

func litPixels(s *Surface) (on int) {
	b := s.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if s.FrameBuffer().RGBAAt(x, y) != (color.RGBA{}) {
				on++
			}
		}
	}
	return on
}

func TestDrawTextFadedVisibleMatchesDrawText(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	a, b := New(image.Rect(0, 0, 64, 16)), New(image.Rect(0, 0, 64, 16))
	a.DrawText(2, 2, "Boot OK", white)
	b.DrawTextFaded(2, 2, "Boot OK", white, texteffect.Visible, texteffect.Dissolve)
	if string(a.FrameBuffer().Pix) != string(b.FrameBuffer().Pix) {
		t.Fatal("a Visible fade must draw exactly like DrawText")
	}
}

func TestDrawTextFadedDissolveThinsTextAndStaysBinary(t *testing.T) {
	white := color.RGBA{255, 255, 255, 255}
	full := New(image.Rect(0, 0, 64, 16))
	full.DrawText(2, 2, "Boot OK", white)
	half := New(image.Rect(0, 0, 64, 16))
	half.DrawTextFaded(2, 2, "Boot OK", white, 0.5, texteffect.Dissolve)
	gone := New(image.Rect(0, 0, 64, 16))
	gone.DrawTextFaded(2, 2, "Boot OK", white, texteffect.Gone, texteffect.Dissolve)

	nFull, nHalf := litPixels(full), litPixels(half)
	if nHalf == 0 || nHalf >= nFull {
		t.Fatalf("half fade lit %d of %d pixels", nHalf, nFull)
	}
	if litPixels(gone) != 0 {
		t.Fatal("a Gone fade must draw nothing")
	}
	for _, p := range half.FrameBuffer().Pix {
		if p != 0 && p != 255 {
			t.Fatalf("dissolve produced a mid-level channel value %d", p)
		}
	}
}

func TestDrawTextFadedBlendMixesTowardBackground(t *testing.T) {
	bg := color.RGBA{0, 0, 0, 255}
	s := New(image.Rect(0, 0, 32, 16))
	s.Clear(bg)
	s.DrawTextFaded(1, 1, "I", color.RGBA{200, 200, 200, 255}, 0.5, texteffect.Blend)
	var maxR uint8
	pix := s.FrameBuffer().Pix
	for i := 0; i < len(pix); i += 4 {
		if pix[i] > maxR {
			maxR = pix[i]
		}
	}
	if maxR < 90 || maxR > 110 {
		t.Fatalf("a 50%% blend of 200 over black should be ~100, got %d", maxR)
	}
}
