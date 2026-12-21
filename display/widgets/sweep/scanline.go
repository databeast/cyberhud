// Package sweep renders one-shot transition overlays: a bright scanline that
// passes over an area once, trailing a glow behind it.
//
// A sweep is a pure function of its config and a texteffect.Progress through
// the pass, from 0 (not yet entered) to 1 (fully left). The caller owns the
// start instant and duration and converts the frame time with
// texteffect.NewProgress, exactly as with the text effects. Nothing is cached
// and nothing reads a clock. A slow panel should simply not draw the sweep.
//
// The sweep is drawn above the text (Z: 0) so the line passes over what it
// sweeps. The head is opaque; on panels with gray levels the trail fades by
// alpha, and on 1-bit panels (Dissolve set) it thins through the shared
// ordered-dither mask so every pixel stays fully on or off.
package sweep

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/widgets"
)

// Direction is the way the scanline travels.
type Direction int

const (
	// Down moves a horizontal line from the top edge to the bottom.
	Down Direction = iota
	// Up moves a horizontal line from the bottom edge to the top.
	Up
	// Right moves a vertical line from the left edge to the right.
	Right
	// Left moves a vertical line from the right edge to the left.
	Left
)

// ScanlineConfig configures a scanline sweep.
type ScanlineConfig struct {
	// Bounds is the area swept, in panel coordinates.
	Bounds image.Rectangle
	// Direction is the way the line travels. The zero value is Down.
	Direction Direction
	// Thickness is the head's width in pixels. Zero means 2.
	Thickness int
	// Trail is the glow length behind the head in pixels. Zero means a quarter
	// of the travel distance, at least 4.
	Trail int
	// Color is the head color at full strength; its alpha scales the trail.
	Color color.RGBA
	// Dissolve draws the trail for a 1-bit panel (ordered-dither thinning).
	Dissolve bool
}

// Scanline renders the sweep at progress p. It returns nil for empty bounds and
// for a pass that has not started (p <= 0) or has finished (p >= 1), so a caller
// can append it unconditionally.
func Scanline(cfg ScanlineConfig, p texteffect.Progress) *widgets.Sprite {
	w, h := cfg.Bounds.Dx(), cfg.Bounds.Dy()
	if w < 1 || h < 1 || p <= 0 || p >= 1 {
		return nil
	}
	vertical := cfg.Direction == Down || cfg.Direction == Up
	length := w
	if vertical {
		length = h
	}
	th, trail := cfg.metrics(length)
	front := headFront(p, length, th, trail)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	head := color.RGBA{cfg.Color.R, cfg.Color.G, cfg.Color.B, 0xFF}

	for d := front - trail; d < front+th; d++ {
		if d < 0 || d >= length {
			continue
		}
		pos := d
		if cfg.Direction == Up || cfg.Direction == Left {
			pos = length - 1 - d
		}
		isHead := d >= front
		// Trail strength rises linearly toward the head.
		k := float64(d-(front-trail)) / float64(trail)
		span := h
		if vertical {
			span = w
		}
		for c := 0; c < span; c++ {
			x, y := pos, c
			if vertical {
				x, y = c, pos
			}
			switch {
			case isHead:
				img.SetRGBA(x, y, head)
			case cfg.Dissolve:
				fade := texteffect.Fade(1 - k)
				if texteffect.Coverage(cfg.Bounds.Min.X+x, cfg.Bounds.Min.Y+y, fade, texteffect.Dissolve) != 0 {
					img.SetRGBA(x, y, head)
				}
			default:
				a := uint32(float64(cfg.Color.A) * k)
				img.SetRGBA(x, y, color.RGBA{
					uint8(uint32(cfg.Color.R) * a / 255),
					uint8(uint32(cfg.Color.G) * a / 255),
					uint8(uint32(cfg.Color.B) * a / 255),
					uint8(a),
				})
			}
		}
	}
	return &widgets.Sprite{Image: img, Place: widgets.At(cfg.Bounds.Min), Label: "sweep-scanline"}
}

// Travelled is how far the head's leading edge has moved into the swept area
// at progress p, in pixels along the direction of travel, from 0 (not entered)
// to the full length (the head has left). It is the exact line Scanline draws
// the head at, so a caller that reveals or erases content behind the beam
// stays locked to it.
func Travelled(cfg ScanlineConfig, p texteffect.Progress) int {
	length := cfg.Bounds.Dx()
	if cfg.Direction == Down || cfg.Direction == Up {
		length = cfg.Bounds.Dy()
	}
	if length < 1 {
		return 0
	}
	th, trail := cfg.metrics(length)
	return min(max(headFront(p.Clamp(), length, th, trail)+th, 0), length)
}

// metrics resolves the head thickness and trail length for a travel length.
func (cfg ScanlineConfig) metrics(length int) (th, trail int) {
	th = cfg.Thickness
	if th <= 0 {
		th = 2
	}
	trail = cfg.Trail
	if trail <= 0 {
		trail = max(4, length/4)
	}
	return th, trail
}

// headFront is the head's leading edge offset at progress p. It travels from
// -th to length+trail, so at p=1 the whole trail has left the area.
func headFront(p texteffect.Progress, length, th, trail int) int {
	return int(float64(p)*float64(length+trail+th)) - th
}
