// Package greeble renders small decorative panel details: pieces of chrome that
// make a layout read as "cyberdeck" without carrying any data.
//
// Every greeble is a pure function of its config and a frame instant, like the
// backdrop package. Nothing is cached and nothing reads a clock; the caller
// passes the frame time from StyleContext.FrameTime. Passing the zero time gives
// the settled frame, which is what a slow (e-paper) panel should draw.
//
// Greebles draw full-on pixels, never a low-alpha color, so they read the same
// on 1-bit panels as on color ones. Fainter on color panels means a darker RGB,
// not a lower alpha.
package greeble

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
)

// BracketsConfig configures four L-shaped corner brackets framing an area.
type BracketsConfig struct {
	// Bounds is the area to frame; the brackets sit inside it.
	Bounds image.Rectangle
	// Inset is the gap between Bounds and the brackets, in pixels.
	Inset int
	// Arm is the length of each bracket arm in pixels. Zero means one sixth of
	// the shorter side of the framed area, at least 4.
	Arm int
	// Thickness is the stroke width in pixels. Zero means 1.
	Thickness int
	// Color is the bracket color. Alpha is ignored: greebles draw opaque pixels.
	Color color.RGBA
	// Breathe is the cycle of a slow arm-length pulse (arms extend and contract
	// by BreatheDepth). Zero means still.
	Breathe time.Duration
	// BreatheDepth is the pulse amplitude as a fraction of the arm. Zero means 0.2.
	BreatheDepth float64
	// Retract pulls the arms back into the corners: 0 (the zero value) is fully
	// drawn, 1 is gone. Drive it with a texteffect.Progress for an entrance or
	// exit.
	Retract texteffect.Progress
}

// Brackets renders the corner brackets at the frame instant at.
func Brackets(cfg BracketsConfig, at time.Time) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 {
		return nil
	}
	in := max(0, cfg.Inset)
	box := image.Rect(in, in, w-in, h-in)
	if box.Dx() < 2 || box.Dy() < 2 {
		return nil
	}
	th := cfg.Thickness
	if th <= 0 {
		th = 1
	}
	arm := float64(cfg.Arm)
	if arm <= 0 {
		arm = math.Max(4, float64(min(box.Dx(), box.Dy()))/6)
	}
	if cfg.Breathe > 0 && !at.IsZero() {
		depth := cfg.BreatheDepth
		if depth <= 0 {
			depth = 0.2
		}
		arm *= 1 + depth*math.Sin(2*math.Pi*cyclePhase(at, cfg.Breathe))
	}
	arm *= 1 - float64(cfg.Retract.Clamp())
	n := int(math.Round(arm))
	n = min(n, box.Dx()/2, box.Dy()/2)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if n < 1 {
		return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "greeble-brackets"}
	}
	src := image.NewUniform(color.RGBA{cfg.Color.R, cfg.Color.G, cfg.Color.B, 0xFF})
	fill := func(r image.Rectangle) { draw.Draw(img, r.Intersect(box), src, image.Point{}, draw.Src) }

	l, t, r, b := box.Min.X, box.Min.Y, box.Max.X, box.Max.Y
	// Top-left.
	fill(image.Rect(l, t, l+n, t+th))
	fill(image.Rect(l, t, l+th, t+n))
	// Top-right.
	fill(image.Rect(r-n, t, r, t+th))
	fill(image.Rect(r-th, t, r, t+n))
	// Bottom-left.
	fill(image.Rect(l, b-th, l+n, b))
	fill(image.Rect(l, b-n, l+th, b))
	// Bottom-right.
	fill(image.Rect(r-n, b-th, r, b))
	fill(image.Rect(r-th, b-n, r, b))

	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "greeble-brackets"}
}

// cyclePhase is how far through a repeating cycle the instant is, in [0, 1),
// from integer nanoseconds so it stays precise for any wall-clock instant.
func cyclePhase(at time.Time, period time.Duration) float64 {
	ns := at.UnixNano() % int64(period)
	if ns < 0 {
		ns += int64(period)
	}
	return float64(ns) / float64(period)
}
