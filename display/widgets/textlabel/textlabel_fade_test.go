package textlabel

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

func opaquePixels(img image.Image) (n int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				n++
			}
		}
	}
	return n
}

func TestFadeThinsLabelAndZeroValueLeavesItAlone(t *testing.T) {
	cfg := Config{Text: "Boot Complete", Bounds: image.Rect(0, 0, 160, 16), Foreground: color.RGBA{255, 255, 255, 255}}
	plain := Render(cfg)

	cfg.Fade = texteffect.Visible
	same := Render(cfg)
	if opaquePixels(plain.Image) != opaquePixels(same.Image) {
		t.Fatal("zero-value Fade must not change the label")
	}

	cfg.Fade = 0.5
	faded := Render(cfg)
	nPlain, nFaded := opaquePixels(plain.Image), opaquePixels(faded.Image)
	if nFaded == 0 || nFaded >= nPlain {
		t.Fatalf("faded label has %d lit pixels vs %d plain", nFaded, nPlain)
	}

	cfg.Fade = texteffect.Gone
	if opaquePixels(Render(cfg).Image) != 0 {
		t.Fatal("a Gone label must be fully transparent")
	}
}
