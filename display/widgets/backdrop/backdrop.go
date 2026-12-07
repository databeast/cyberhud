// Package backdrop renders full-area decorative backgrounds for display modes:
// a slowly drifting grid, a sparse twinkling noise shimmer, and a color
// gradient.
//
// Each backdrop is a pure function of its config and a frame instant. Nothing is
// cached and nothing reads a clock; the caller passes the frame time it got from
// StyleContext.FrameTime. Passing the zero time gives the settled frame, which is
// what a slow (e-paper) panel should draw. The grid drifts, the shimmer
// twinkles, and the gradient can breathe (pulse its intensity).
//
// Backdrops are meant to sit beneath text: put the returned sprite at Z: -1.
// They are faint by design. On panels with gray levels intensity is carried by
// alpha; on 1-bit panels (Dissolve set) a faint mid-level would vanish, so lines
// become sparse dots, motes are either fully on or off, and a gradient becomes an
// ordered dither whose dot density follows its brightness.
package backdrop

import (
	"image"
	"image/color"
	"math"
	"time"
)

// phase returns how far through a repeating cycle of length period the instant
// at is, in [0, 1). Computed from integer nanoseconds so it stays precise for
// any wall-clock instant. The zero time and a non-positive period give 0.
func phase(at time.Time, period time.Duration) float64 {
	if at.IsZero() || period <= 0 {
		return 0
	}
	ns := at.UnixNano() % int64(period)
	if ns < 0 {
		ns += int64(period)
	}
	return float64(ns) / float64(period)
}

// plot writes c at coverage w (0..1) into img, keeping the brighter of what is
// there and the new value, so overlapping elements never sum past their color.
func plot(img *image.RGBA, x, y int, c color.RGBA, w float64) {
	if w <= 0 || !(image.Point{x, y}.In(img.Rect)) {
		return
	}
	if w > 1 {
		w = 1
	}
	a := uint8(math.Round(float64(c.A) * w))
	i := img.PixOffset(x, y)
	if a <= img.Pix[i+3] {
		return
	}
	// Premultiplied RGBA.
	img.Pix[i] = uint8(uint32(c.R) * uint32(a) / 255)
	img.Pix[i+1] = uint8(uint32(c.G) * uint32(a) / 255)
	img.Pix[i+2] = uint8(uint32(c.B) * uint32(a) / 255)
	img.Pix[i+3] = a
}

// hash is a small integer hash for deterministic placement.
func hash(a, b, c uint32) uint32 {
	h := a*0x9E3779B1 ^ b*0x85EBCA6B ^ c*0xC2B2AE35
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}
