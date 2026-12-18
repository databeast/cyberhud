package scene

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_popsquares/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
)

// grid draws the scene at time t on a w x h canvas and returns the backdrop.
func grid(p source.Policy, w, h int, t float64, mono bool) *image.RGBA {
	sc := With(p)
	c := kit.NewCanvas(w, h, sc, mono)
	c.T = t
	sc.Draw(c)
	return c.Back
}

// The grid is full-bleed: every pixel is painted.
func TestGridFillsPanelEdgeToEdge(t *testing.T) {
	img := grid(source.DefaultPolicy(), 320, 240, 1.5, false)
	b := img.Bounds()
	for _, pt := range [][2]int{{0, 0}, {b.Dx() - 1, 0}, {0, b.Dy() - 1}, {b.Dx() - 1, b.Dy() - 1}, {b.Dx() / 2, b.Dy() / 2}} {
		if img.RGBAAt(pt[0], pt[1]).A == 0 {
			t.Fatalf("pixel (%d,%d) is transparent: the grid is not full-bleed", pt[0], pt[1])
		}
	}
}

// At the default pop rate only a minority of cells are brightly lit: an idle
// twinkle, not a light show.
func TestFieldIsCalm(t *testing.T) {
	img := grid(source.DefaultPolicy(), 320, 240, 1.5, false)
	b := img.Bounds()
	var bright, total int
	for y := b.Min.Y; y < b.Max.Y; y += 4 {
		for x := b.Min.X; x < b.Max.X; x += 4 {
			c := img.RGBAAt(x, y)
			if 0.299*float64(c.R)+0.587*float64(c.G)+0.114*float64(c.B) > 180 {
				bright++
			}
			total++
		}
	}
	if frac := float64(bright) / float64(total); frac > 0.4 {
		t.Fatalf("field is too busy: %.1f%% of samples are brightly lit", frac*100)
	}
}

// Cells do not pulse in lock-step: their phases are scattered.
func TestPulseDoesNotRepeatAcrossCells(t *testing.T) {
	seen := map[int]int{}
	for gy := 0; gy < 8; gy++ {
		for gx := 0; gx < 8; gx++ {
			seen[int(cellHash(gx, gy)*20)]++
		}
	}
	if len(seen) < 10 {
		t.Fatalf("cell phases are not well scattered: only %d distinct buckets across 64 cells", len(seen))
	}
}

// The slow-panel still fills the panel and is neither all black nor all
// white.
func TestStillIsNonBlank(t *testing.T) {
	img := grid(source.DefaultPolicy(), 400, 300, Still, true)
	b := img.Bounds()
	var black, white, total int
	for y := b.Min.Y; y < b.Max.Y; y += 3 {
		for x := b.Min.X; x < b.Max.X; x += 3 {
			c := img.RGBAAt(x, y)
			switch lum := (int(c.R) + int(c.G) + int(c.B)) / 3; {
			case lum < 8:
				black++
			case lum > 247:
				white++
			}
			total++
		}
	}
	if black == total || white == total {
		t.Fatalf("still is blank: %d black, %d white of %d samples", black, white, total)
	}
}
