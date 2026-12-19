package scrollbar

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

func TestSignCoversConfig(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	signcheck.Covers(t, Config{
		TotalItems:   20,
		VisibleItems: 5,
		ScrollOffset: 3,
		Bounds:       image.Rect(1, 2, 5, 42),
		Foreground:   c,
		Background:   c,
	}, sign, nil)
}
