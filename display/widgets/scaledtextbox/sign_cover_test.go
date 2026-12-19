package scaledtextbox

import (
	"image"
	"image/color"
	"testing"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/widgets/signcheck"
	"github.com/databeast/cyberhud/display/widgets/textbox"
)

func TestSignCoversConfig(t *testing.T) {
	small, ok1 := font.Get("spleen-5x8")
	big, ok2 := font.Get("spleen-8x16")
	if !ok1 || !ok2 {
		t.Fatal("spleen-5x8 and spleen-8x16 must be registered")
	}
	signcheck.Covers(t, Config{
		LogicalSize:   image.Pt(40, 20),
		TargetSize:    image.Pt(80, 40),
		Position:      image.Pt(1, 2),
		Text:          "hello",
		Font:          small,
		Alignment:     textbox.Center,
		VAlign:        textbox.Bottom,
		Overflow:      textbox.Wrap,
		Foreground:    color.RGBA{R: 10, G: 20, B: 30, A: 40},
		LineSpacing:   1,
		PadX:          1,
		PadY:          1,
		Border:        true,
		FontOverrides: []font.Face{big},
		Label:         "box",
	}, sign, []any{small, big})
}
