package font_test

import (
	"image"
	"image/color"
	"testing"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"pgregory.net/rapid"
)

// --- From: draw_prop_test.go ---

// For any valid font Face, character, position (x, y), foreground color, and
// target image, DrawGlyph sets exactly those pixels where the corresponding
// GlyphRow bit is 1 AND the pixel coordinate falls within image bounds,
// and does NOT modify any other pixels.

func genSmallImage(t *rapid.T) *image.RGBA {
	w := rapid.IntRange(5, 50).Draw(t, "imgWidth")
	h := rapid.IntRange(5, 50).Draw(t, "imgHeight")
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

func genPosition(t *rapid.T) (int, int) {
	x := rapid.IntRange(-20, 60).Draw(t, "x")
	y := rapid.IntRange(-20, 60).Draw(t, "y")
	return x, y
}

func genRune(t *rapid.T) rune {
	return rune(rapid.IntRange(32, 126).Draw(t, "char"))
}

func genColor(t *rapid.T) color.RGBA {
	// Generate a non-black color so we can distinguish set pixels from background
	r := rapid.IntRange(1, 255).Draw(t, "colorR")
	g := rapid.IntRange(0, 255).Draw(t, "colorG")
	b := rapid.IntRange(0, 255).Draw(t, "colorB")
	a := rapid.IntRange(1, 255).Draw(t, "colorA")
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}
}

func TestProp_DrawGlyphPixelFidelity(t *testing.T) {
	face := font.Default()
	if face == nil {
		t.Skip("no default face registered")
	}

	rapid.Check(t, func(t *rapid.T) {
		img := genSmallImage(t)
		x, y := genPosition(t)
		ch := genRune(t)
		fg := genColor(t)

		bounds := img.Bounds()
		metrics := face.Metrics()

		// Save a copy of the image before DrawGlyph
		original := image.NewRGBA(bounds)
		copy(original.Pix, img.Pix)

		// Call DrawGlyph
		font.DrawGlyph(img, face, ch, x, y, fg)

		// Compute the expected set of pixels that should be modified.
		// A pixel (px, py) should be set if:
		//   1. It corresponds to a bit=1 in GlyphRow for the character
		//   2. It falls within the image bounds
		type pixel struct{ x, y int }
		expectedSet := make(map[pixel]bool)

		for row := 0; row < metrics.GlyphHeight; row++ {
			py := y + row
			if py < bounds.Min.Y || py >= bounds.Max.Y {
				continue
			}
			bits := face.GlyphRow(ch, row)
			for col := 0; col < metrics.GlyphWidth; col++ {
				px := x + col
				if px < bounds.Min.X || px >= bounds.Max.X {
					continue
				}
				if bits&(1<<uint(31-col)) != 0 {
					expectedSet[pixel{px, py}] = true
				}
			}
		}

		// Verify: every pixel in expectedSet is set to the expected color.
		// When fg.A == 255, the pixel should match fg exactly.
		// When fg.A < 255, the pixel is alpha-blended against the original dst.
		for p := range expectedSet {
			got := img.RGBAAt(p.x, p.y)
			var want color.RGBA
			if fg.A == 255 {
				want = fg
			} else {
				// Source-over blend against original pixel (zero on a fresh image).
				dst := original.RGBAAt(p.x, p.y)
				aa := uint32(fg.A)
				invA := 255 - aa
				want = color.RGBA{
					R: uint8((uint32(fg.R)*aa + uint32(dst.R)*invA) / 255),
					G: uint8((uint32(fg.G)*aa + uint32(dst.G)*invA) / 255),
					B: uint8((uint32(fg.B)*aa + uint32(dst.B)*invA) / 255),
					A: uint8(aa + (uint32(dst.A)*invA)/255),
				}
			}
			if got != want {
				t.Fatalf("pixel (%d,%d) should be %v but got %v (ch=%q, pos=(%d,%d), fg=%v)",
					p.x, p.y, want, got, ch, x, y, fg)
			}
		}

		// Verify: no other pixels were modified
		for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
			for px := bounds.Min.X; px < bounds.Max.X; px++ {
				if expectedSet[pixel{px, py}] {
					continue
				}
				got := img.RGBAAt(px, py)
				orig := original.RGBAAt(px, py)
				if got != orig {
					t.Fatalf("pixel (%d,%d) was modified but shouldn't be: got %v, original %v (ch=%q, pos=(%d,%d))",
						px, py, got, orig, ch, x, y)
				}
			}
		}
	})
}
