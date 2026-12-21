package gradient

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

func TestSignCoversConfig(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	signcheck.Covers(t, Config{
		Style:  Radial,
		Angle:  45,
		Bounds: image.Rect(1, 2, 21, 12),
		Stops:  []ColorStop{{Position: 0.1, Color: c}, {Position: 0.9, Color: c}},
	}, sign, nil)
}
