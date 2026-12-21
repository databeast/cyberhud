package testwidgets

import (
	"image"
	"testing"
	"time"

	font "github.com/databeast/cyberhud/display/surface/fonts"
)

// TestWidgetOutputIsPremultiplied checks the sprite contract's pixel rule,
// which the image type cannot enforce: every widget's output is
// premultiplied, so no channel exceeds alpha. It samples every showcased
// widget configuration at a small and a large panel, on color and 1-bit
// panels, at its first frame and after its settle time.
func TestWidgetOutputIsPremultiplied(t *testing.T) {
	face := font.Default()
	sizes := []image.Point{{128, 64}, {240, 240}}
	for _, e := range showcase() {
		for _, size := range sizes {
			for _, mono := range []bool{false, true} {
				d := e.build(demoEnv{size: size, face: face, mono: mono})
				frames := []time.Duration{0, max(e.settle, 500*time.Millisecond)}
				for _, step := range frames {
					s := d(step)
					if s == nil || s.Image == nil {
						continue
					}
					if x, y, ok := firstUnpremultiplied(s.Image); !ok {
						c := s.Image.RGBAAt(x, y)
						t.Errorf("%s %v mono=%v after %v: pixel (%d,%d) = %v has a channel above alpha",
							e.name(), size, mono, step, x, y, c)
					}
				}
			}
		}
	}
}

// firstUnpremultiplied reports whether every pixel of img has R, G and B at
// most A, and the first that does not.
func firstUnpremultiplied(img *image.RGBA) (x, y int, ok bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R > c.A || c.G > c.A || c.B > c.A {
				return x, y, false
			}
		}
	}
	return 0, 0, true
}
