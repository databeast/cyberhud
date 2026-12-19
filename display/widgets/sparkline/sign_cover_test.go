package sparkline

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

func TestSignCoversConfig(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	signcheck.Covers(t, Config{
		Data:       []float64{0.2, 0.8},
		Style:      Bar,
		Bounds:     image.Rect(1, 2, 21, 12),
		Foreground: c,
		Background: c,
	}, sign, nil)
}
