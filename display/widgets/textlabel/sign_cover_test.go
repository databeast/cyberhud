package textlabel

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

func TestSignCoversConfig(t *testing.T) {
	small, ok1 := font.Get("spleen-5x8")
	big, ok2 := font.Get("spleen-8x16")
	if !ok1 || !ok2 {
		t.Fatal("spleen-5x8 and spleen-8x16 must be registered")
	}
	signcheck.Covers(t, Config{
		Text:       "hello",
		Bounds:     image.Rect(1, 2, 41, 12),
		Font:       small,
		Alignment:  Center,
		Foreground: color.RGBA{R: 10, G: 20, B: 30, A: 40},
		Fade:       0.25,
		FadeStyle:  texteffect.Blend,
	}, sign, []any{small, big})
}
