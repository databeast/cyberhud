// Package texteffect holds the shared, stateless text effects: decrypt-resolve,
// typewriter reveal, and fade-as-dissolve.
//
// Every effect is a pure function of its progress. Nothing here keeps state, reads
// a clock, or allocates a timer; a mode owns only a start instant and a duration,
// turns the frame instant into a [Progress] with [NewProgress], and feeds that in.
// The same progress and seed always give the same frame, so snapshots are
// deterministic and a slow panel simply passes progress 1 to get the final text.
//
// Text effects (Decrypt, Typewriter) are string to string, so they ride the row
// plane on every panel. Opacity is the [Fade] type: applied per pixel by [Apply]
// for sprites and by the surface for row-plane text. On a 1-bit panel a fade
// cannot be mid-level, so [Dissolve] drops pixels through an ordered-dither mask;
// on gray and color panels [Blend] scales alpha smoothly.
package texteffect

import (
	"image"
	"math"
	"time"
)

// Progress is how far through an effect a frame is, from 0 (start) to 1 (done).
type Progress float64

// NewProgress converts a frame instant into progress through an effect that
// began at start and lasts d. Before start it is 0; at or after start+d it is 1.
// A non-positive duration is an effect that is already done.
func NewProgress(now, start time.Time, d time.Duration) Progress {
	if d <= 0 {
		return 1
	}
	return Progress(float64(now.Sub(start)) / float64(d)).Clamp()
}

// ProgressOf is progress through an effect of duration d that has run for
// elapsed. It is NewProgress for callers that count elapsed time themselves, such
// as a phase machine advanced by region-clock deltas.
func ProgressOf(elapsed, d time.Duration) Progress {
	if d <= 0 {
		return 1
	}
	return Progress(float64(elapsed) / float64(d)).Clamp()
}

// Clamp bounds p to [0, 1].
func (p Progress) Clamp() Progress {
	switch {
	case p < 0 || p != p:
		return 0
	case p > 1:
		return 1
	}
	return p
}

// Ease applies smoothstep, so an effect eases in and out instead of starting and
// stopping at full speed.
func (p Progress) Ease() Progress {
	c := float64(p.Clamp())
	return Progress(c * c * (3 - 2*c))
}

// Step quantizes p into 0..n whole steps. A mode folds Step into its render
// cache key so the region re-renders when the effect visibly changes and skips
// frames where it does not.
func (p Progress) Step(n int) int {
	if n <= 0 {
		return 0
	}
	return int(float64(p.Clamp()) * float64(n))
}

// Fade is how much of a text row or sprite has faded away: 0 is fully visible and
// 1 is gone. Visible is the zero value on purpose, so a view that never mentions
// fading draws normally.
type Fade float64

const (
	// Visible is no fade at all.
	Visible Fade = 0
	// Gone is fully faded out.
	Gone Fade = 1
)

// FadeIn is the fade of a row that is appearing: Gone at progress 0, Visible at 1.
func FadeIn(p Progress) Fade { return Fade(1 - p.Clamp()) }

// FadeOut is the fade of a row that is disappearing: Visible at progress 0, Gone at 1.
func FadeOut(p Progress) Fade { return Fade(p.Clamp()) }

// FadeFromOpacity converts an opacity in [0, 1] (1 = fully visible) to a Fade.
func FadeFromOpacity(o float64) Fade { return Fade(1 - o).Clamp() }

// Clamp bounds f to [0, 1].
func (f Fade) Clamp() Fade {
	switch {
	case f < 0 || f != f:
		return 0
	case f > 1:
		return 1
	}
	return f
}

// Opacity is the visible fraction, 1 - f.
func (f Fade) Opacity() float64 { return 1 - float64(f.Clamp()) }

// FadeStyle selects how a Fade is realised in pixels.
type FadeStyle int

const (
	// Dissolve drops pixels through an ordered-dither mask. Every pixel stays fully
	// on or fully off, so it reads correctly on 1-bit panels where a mid-level
	// color would vanish or clip to solid.
	Dissolve FadeStyle = iota
	// Blend scales each pixel's coverage smoothly, for panels with gray levels.
	Blend
)

// bayer is the 8x8 ordered-dither matrix, a permutation of 0..63.
var bayer = func() (m [8][8]uint8) {
	cur := [][]int{{0}}
	for size := 1; size < 8; size *= 2 {
		next := make([][]int, size*2)
		for i := range next {
			next[i] = make([]int, size*2)
		}
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				v := cur[y][x]
				next[y][x] = 4 * v
				next[y][x+size] = 4*v + 2
				next[y+size][x] = 4*v + 3
				next[y+size][x+size] = 4*v + 1
			}
		}
		cur = next
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			m[y][x] = uint8(cur[y][x])
		}
	}
	return m
}()

// Coverage reports how much of the pixel at panel coordinate (x, y) survives the
// fade, as 0 (erased) to 255 (untouched). Dissolve only ever returns 0 or 255.
// Pixels survive monotonically: any pixel kept at some fade is also kept at every
// smaller fade, so a dissolve never flickers pixels back on while fading out.
func Coverage(x, y int, f Fade, st FadeStyle) uint8 {
	op := f.Opacity()
	switch {
	case op >= 1:
		return 255
	case op <= 0:
		return 0
	}
	if st == Blend {
		return uint8(math.Round(op * 255))
	}
	threshold := (float64(bayer[y&7][x&7]) + 0.5) / 64
	if op > threshold {
		return 255
	}
	return 0
}

// ApplyEdges fades the top and bottom bands of img in place: the first top
// rows and the last bottom rows ramp linearly from invisible at the edge to
// fully visible inward, and the middle is left untouched. origin is where img's
// top-left sits on the panel, as for Apply. A band of zero or less is skipped.
func ApplyEdges(img *image.RGBA, origin image.Point, top, bottom int, st FadeStyle) {
	if img == nil {
		return
	}
	b := img.Bounds()
	h := b.Dy()
	for y := 0; y < h; y++ {
		op := 1.0
		if top > 0 && y < top {
			op = math.Min(op, (float64(y)+0.5)/float64(top))
		}
		if bottom > 0 && y >= h-bottom {
			op = math.Min(op, (float64(h-1-y)+0.5)/float64(bottom))
		}
		if op >= 1 {
			continue
		}
		f := FadeFromOpacity(op)
		py := b.Min.Y + y
		for x := b.Min.X; x < b.Max.X; x++ {
			i := img.PixOffset(x, py)
			if img.Pix[i+3] == 0 {
				continue
			}
			c := uint32(Coverage(origin.X+x-b.Min.X, origin.Y+y, f, st))
			if c == 255 {
				continue
			}
			for k := 0; k < 4; k++ {
				img.Pix[i+k] = uint8(uint32(img.Pix[i+k]) * c / 255)
			}
		}
	}
}

// Apply fades img in place. origin is where img's top-left sits on the panel, so
// the dither mask lines up with the panel and a dissolving sprite and dissolving
// row text of the same fade use the same pixel pattern.
func Apply(img *image.RGBA, origin image.Point, f Fade, st FadeStyle) {
	if img == nil || f.Clamp() == Visible {
		return
	}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			i := img.PixOffset(x, y)
			if img.Pix[i+3] == 0 {
				continue
			}
			c := uint32(Coverage(origin.X+x-b.Min.X, origin.Y+y-b.Min.Y, f, st))
			if c == 255 {
				continue
			}
			// The image is premultiplied RGBA, so scaling all four channels by the
			// coverage keeps it a valid premultiplied pixel.
			for k := 0; k < 4; k++ {
				img.Pix[i+k] = uint8(uint32(img.Pix[i+k]) * c / 255)
			}
		}
	}
}
