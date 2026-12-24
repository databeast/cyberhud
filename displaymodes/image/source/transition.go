package source

import (
	"image"
	"math"
)

// Transition is how a slideshow changes from one picture to the next.
type Transition string

const (
	TransitionCut       Transition = "cut"        // the next picture replaces the last at once
	TransitionFade      Transition = "fade"       // cross-fade
	TransitionPushLeft  Transition = "push-left"  // the next picture pushes the last off to the left
	TransitionPushRight Transition = "push-right" // ... to the right
	TransitionPushUp    Transition = "push-up"    // ... upward
	TransitionPushDown  Transition = "push-down"  // ... downward
	TransitionWipe      Transition = "wipe"       // a vertical edge sweeps left to right
	TransitionScan      Transition = "scan"       // a bright scanline sweeps down, revealing the next picture
	TransitionIris      Transition = "iris"       // the next picture opens from the center as a circle
	TransitionBlinds    Transition = "blinds"     // horizontal slats turn over to the next picture
	TransitionDissolve  Transition = "dissolve"   // pixels swap to the next picture at random
	TransitionGlitch    Transition = "glitch"     // torn, shifting bands of signal flip to the next picture
	TransitionRandom    Transition = "random"     // a different one of the above each change
)

// Transitions lists every transition, in display order.
var Transitions = []Transition{
	TransitionCut, TransitionFade,
	TransitionPushLeft, TransitionPushRight, TransitionPushUp, TransitionPushDown,
	TransitionWipe, TransitionScan, TransitionIris, TransitionBlinds,
	TransitionDissolve, TransitionGlitch, TransitionRandom,
}

// randomPool is what TransitionRandom picks among: every transition that
// shows something.
var randomPool = Transitions[1 : len(Transitions)-1]

// Pick is the transition TransitionRandom stands for at seed.
func Pick(seed int) Transition {
	n := len(randomPool)
	return randomPool[((seed%n)+n)%n]
}

// Ease is the progress of a transition of linear progress t: slow at either
// end, so a push or a wipe does not start and stop abruptly.
func Ease(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

// Blend is the frame t of the way (0 to 1) through the transition kind from
// from to to. Both are the same size; a mismatch, a cut, or t of 1 or more
// gives to, and t of 0 or less gives from. The pictures are not modified.
func Blend(from, to *image.RGBA, kind Transition, t float64) *image.RGBA {
	if t <= 0 {
		return from
	}
	if t >= 1 || kind == TransitionCut || from.Rect != to.Rect {
		return to
	}
	w, h := to.Rect.Dx(), to.Rect.Dy()
	out := image.NewRGBA(to.Rect)
	switch kind {
	case TransitionPushLeft:
		off := int(t * float64(w))
		for y := 0; y < h; y++ {
			o, f, n := row(out, y), row(from, y), row(to, y)
			copy(o[:4*(w-off)], f[4*off:])
			copy(o[4*(w-off):], n[:4*off])
		}
	case TransitionPushRight:
		off := int(t * float64(w))
		for y := 0; y < h; y++ {
			o, f, n := row(out, y), row(from, y), row(to, y)
			copy(o[4*off:], f[:4*(w-off)])
			copy(o[:4*off], n[4*(w-off):])
		}
	case TransitionPushUp:
		off := int(t * float64(h))
		for y := 0; y < h; y++ {
			if y+off < h {
				copy(row(out, y), row(from, y+off))
			} else {
				copy(row(out, y), row(to, y+off-h))
			}
		}
	case TransitionPushDown:
		off := int(t * float64(h))
		for y := 0; y < h; y++ {
			if y < off {
				copy(row(out, y), row(to, y+h-off))
			} else {
				copy(row(out, y), row(from, y-off))
			}
		}
	case TransitionWipe:
		edge := int(t * float64(w))
		for y := 0; y < h; y++ {
			o := row(out, y)
			copy(o[:4*edge], row(to, y))
			copy(o[4*edge:], row(from, y)[4*edge:])
		}
	case TransitionScan:
		edge := int(t * float64(h))
		for y := 0; y < h; y++ {
			switch {
			case y < edge:
				copy(row(out, y), row(to, y))
			case y == edge:
				brighten(row(out, y), row(from, y))
			default:
				copy(row(out, y), row(from, y))
			}
		}
	case TransitionIris:
		cx, cy := float64(w)/2, float64(h)/2
		r := t * math.Hypot(cx, cy)
		r2 := r * r
		for y := 0; y < h; y++ {
			o, f, n := row(out, y), row(from, y), row(to, y)
			dy := float64(y) + 0.5 - cy
			for x := 0; x < w; x++ {
				dx := float64(x) + 0.5 - cx
				src := f
				if dx*dx+dy*dy <= r2 {
					src = n
				}
				copy(o[4*x:4*x+4], src[4*x:4*x+4])
			}
		}
	case TransitionBlinds:
		slat := max((h+7)/8, 1)
		for y := 0; y < h; y++ {
			if float64(y%slat) < t*float64(slat) {
				copy(row(out, y), row(to, y))
			} else {
				copy(row(out, y), row(from, y))
			}
		}
	case TransitionDissolve:
		for y := 0; y < h; y++ {
			o, f, n := row(out, y), row(from, y), row(to, y)
			for x := 0; x < w; x++ {
				src := f
				if hash(x, y) < t {
					src = n
				}
				copy(o[4*x:4*x+4], src[4*x:4*x+4])
			}
		}
	case TransitionGlitch:
		glitch(out, from, to, t)
	default: // fade
		for i := range out.Pix {
			a, b := float64(from.Pix[i]), float64(to.Pix[i])
			out.Pix[i] = uint8(a + (b-a)*t + 0.5)
		}
	}
	return out
}

// glitch tears the picture into horizontal bands. Each band flips to the next
// picture at its own moment and is thrown sideways, further the nearer the
// middle of the transition, by an amount that changes ten times over it.
func glitch(out, from, to *image.RGBA, t float64) {
	w, h := to.Rect.Dx(), to.Rect.Dy()
	band := max(h/16, 1)
	tick := int(t * 10)
	amp := (1 - math.Abs(2*t-1)) * float64(w) / 4
	for y := 0; y < h; y++ {
		k := y / band
		src := from
		if t >= 0.1+0.8*hash(k, 1000) {
			src = to
		}
		shift := int((hash(k, tick) - 0.5) * 2 * amp)
		s, o := row(src, y), row(out, y)
		shift = ((shift % w) + w) % w
		copy(o[4*shift:], s[:4*(w-shift)])
		copy(o[:4*shift], s[4*(w-shift):])
	}
}

// brighten writes src into dst with every channel moved three quarters of the
// way to white: the leading edge of a scan.
func brighten(dst, src []byte) {
	for i, c := range src {
		if i%4 == 3 {
			dst[i] = c
			continue
		}
		dst[i] = c + uint8((255-int(c))*3/4)
	}
}

// row is the pixel bytes of line y of img, which starts at the origin.
func row(img *image.RGBA, y int) []byte {
	return img.Pix[y*img.Stride : y*img.Stride+4*img.Rect.Dx()]
}

// hash maps (a, b) to a fixed pseudo-random number in [0, 1).
func hash(a, b int) float64 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA77
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return float64(h) / 4294967296.0
}
