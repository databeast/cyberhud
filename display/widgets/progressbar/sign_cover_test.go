package progressbar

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
		Style:        Arc,
		Orientation:  OrientVertical,
		Value:        0.5,
		Bounds:       image.Rect(1, 2, 21, 12),
		Foreground:   c,
		Background:   c,
		Gradient:     &GradientFill{Stops: []gradient.ColorStop{{Position: 0.1, Color: c}, {Position: 0.9, Color: c}}},
		SegmentCount: 4,
		SegmentGap:   1,
		Thickness:    2,
		SweepAngle:   270,
		RoundedCaps:  true,
		BorderWidth:  1,
		BorderWall:   1,
		BorderColor:  c,
		Markers:      []ThresholdMarker{{Value: 0.7, Color: c}},
		Animation:    AnimationConfig{Type: Shimmer, Period: time.Second, Speed: 20},
		animElapsed:  time.Millisecond,
	}, sign, nil)
}
