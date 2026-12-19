package led

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

func TestSignCoversConfig(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	signcheck.Covers(t, Config{
		Shape:        Square,
		State:        Warning,
		Brightness:   0.5,
		Diameter:     10,
		Bounds:       image.Rect(1, 2, 11, 12),
		Foreground:   c,
		Background:   c,
		WarningColor: c,
		Gradient:     &GradientConfig{Stops: []gradient.ColorStop{{Position: 0.1, Color: c}, {Position: 0.9, Color: c}}},
		GlowEnabled:  true,
		GlowRadius:   2,
		BorderWidth:  1,
		BorderColor:  c,
		ShineStyle:   ShineDot,
		ShineOpacity: 100,
		Animation:    AnimationConfig{Type: Pulse, Period: time.Second, MinBrightness: 0.3},
		Group: []GroupEntry{{
			State: Off, Foreground: c, WarningColor: c, Shape: Diamond,
			BorderWidth: 1, BorderColor: c, GlowEnabled: true, GlowRadius: 1,
		}},
		Orientation: Vertical,
		Spacing:     2,
		animElapsed: time.Millisecond,
	}, sign, nil)
}
