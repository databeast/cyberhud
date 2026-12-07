package testsnapshot

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"testing"
	"time"

	// attract_cube animates from frameclock, so it advances under the frozen
	// snapshot clock.
	_ "github.com/databeast/cyberhud/display/modes/attract_cube"
)

// TestGIFTimelineDoesNotDrift checks that rounding to centiseconds tracks the
// real elapsed time instead of accumulating per-frame rounding error.
func TestGIFTimelineDoesNotDrift(t *testing.T) {
	tl := gifTimeline{interval: 33 * time.Millisecond}
	total := 0
	for i := 0; i < 900; i++ {
		total += tl.next()
	}
	// 900 frames x 33ms = 29.7s = 2970cs.
	if total != 2970 {
		t.Fatalf("900 frames at 33ms played back in %dcs, want 2970cs", total)
	}
}

// TestPalettizeGrayIsExact checks gray panel output survives palettization
// pixel for pixel.
func TestPalettizeGrayIsExact(t *testing.T) {
	g := image.NewGray(image.Rect(0, 0, 16, 16))
	for i := range g.Pix {
		g.Pix[i] = uint8(i)
	}
	frame, lossy := palettize(g)
	if lossy {
		t.Fatal("gray frame reported lossy")
	}
	assertSamePixels(t, g, frame)
}

// TestPalettizeFlatColorIsExact checks a color frame with at most 256 distinct
// colors is reproduced exactly.
func TestPalettizeFlatColorIsExact(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := 0; i < 256; i++ {
		img.Set(i%16, i/16, color.RGBA{R: uint8(i), G: uint8(255 - i), B: uint8(i * 7), A: 0xff})
	}
	frame, lossy := palettize(img)
	if lossy {
		t.Fatal("256-color frame reported lossy")
	}
	assertSamePixels(t, img, frame)
}

// TestPalettizeRichColorIsQuantized checks a frame with more than 256 colors
// is reported lossy and still fits a legal GIF palette.
func TestPalettizeRichColorIsQuantized(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 4), G: uint8(y * 4), B: 128, A: 0xff})
		}
	}
	frame, lossy := palettize(img)
	if !lossy {
		t.Fatal("4096-color frame not reported lossy")
	}
	if n := len(frame.Palette); n == 0 || n > gifMaxColors {
		t.Fatalf("palette has %d colors, want 1..%d", n, gifMaxColors)
	}
}

// TestAnimationFinalFrameMatchesSnapshot is the hardware-veracity check: the
// last GIF frame must be pixel-identical to the PNG RenderSnapshot writes after
// the same number of passes.
func TestAnimationFinalFrameMatchesSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name     string
		category DisplayCategory
	}{
		{"mono", CategoryMono},
		{"grayscale", CategoryGrayscale},
		{"color", CategoryColor},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			const frames = 12
			opts := []SnapshotOption{
				WithMode("attract_cube"),
				WithDimensions(128, 64),
				WithDisplayCategory(tc.category),
				WithOutputDir(dir),
				WithBasename("cube"),
				WithFrameCount(frames),
			}

			res := RenderAnimation(t, opts...)
			VerifyAnimation(t, res, 128, 64)
			if res.Frames != frames {
				t.Fatalf("captured %d frames, want %d", res.Frames, frames)
			}

			pngPath := RenderSnapshot(t, opts...)

			anim := decodeGIF(t, res.Path)
			still := decodePNGFile(t, pngPath)
			if res.LossyFrames == 0 {
				assertSamePixels(t, still, anim.Image[len(anim.Image)-1])
			}

			if allFramesIdentical(anim) {
				t.Fatal("every frame identical: the frame clock did not advance the animation")
			}
		})
	}
}

func decodePNGFile(t *testing.T, path string) image.Image {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func allFramesIdentical(anim *gif.GIF) bool {
	first := anim.Image[0]
	for _, f := range anim.Image[1:] {
		for i := range f.Pix {
			if f.Palette[f.Pix[i]] != first.Palette[first.Pix[i]] {
				return false
			}
		}
	}
	return true
}

func assertSamePixels(t *testing.T, want, got image.Image) {
	t.Helper()
	b := want.Bounds()
	if got.Bounds().Size() != b.Size() {
		t.Fatalf("size %v, want %v", got.Bounds().Size(), b.Size())
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			wr, wg, wb, _ := want.At(x, y).RGBA()
			gr, gg, gb, _ := got.At(x, y).RGBA()
			if wr>>8 != gr>>8 || wg>>8 != gg>>8 || wb>>8 != gb>>8 {
				t.Fatalf("pixel (%d,%d): got %02x%02x%02x, want %02x%02x%02x",
					x, y, gr>>8, gg>>8, gb>>8, wr>>8, wg>>8, wb>>8)
			}
		}
	}
}
