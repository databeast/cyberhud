package borderframe

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/signcheck"
)

// signedState is everything signWithState reads: the config and the widget
// state the render draws from.
type signedState struct {
	Cfg    Config
	Anim   animationState
	Static bool
}

func TestSignCoversConfigAndState(t *testing.T) {
	c := color.RGBA{R: 10, G: 20, B: 30, A: 40}
	opacity := 0.5
	show := true
	base := signedState{
		Cfg: Config{
			Bounds:        image.Rect(1, 2, 65, 34),
			TileSet:       "border",
			Theme:         "sharp",
			ColorTint:     c,
			Background:    c,
			GradientStops: []gradient.ColorStop{{Position: 0.1, Color: c}, {Position: 0.9, Color: c}},
			GlowRadius:    2,
			GlowColor:     c,
			PulseCycle:    time.Second,
			ScanSpeed:     10,
			ScanLength:    16,
			CornerAccent:  true,
			CornerFlash:   true,
			FlashDuration: 150 * time.Millisecond,
			FlashInterval: 2 * time.Second,
			InnerBorder:   true,
			InnerOffset:   4,
			InnerColor:    c,
			InnerTileSet:  "border",
			SegmentReveal: true,
			RevealSpeed:   30,
			RevealOrigin:  BottomRight,
			NotchInterval: 8,
			NotchLength:   2,
			Opacity:       &opacity,
			ShowBorder:    &show,
		},
		Anim: animationState{
			pulsePhase:    0.25,
			scanPosition:  3.5,
			flashElapsed:  time.Millisecond,
			revealedTiles: 3,
			revealDone:    true,
		},
	}
	signcheck.Covers(t, base, func(s signedState) uint64 {
		w := &Widget{cfg: s.Cfg, anim: s.Anim, staticMode: s.Static}
		return w.signWithState(s.Cfg)
	}, nil, "Anim.revealAccum")
}
