package postfx

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// block is a 40x30 layer with an opaque white 10x6 bar in the middle.
func block() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for y := 12; y < 18; y++ {
		for x := 15; x < 25; x++ {
			img.SetRGBA(x, y, color.RGBA{0xFF, 0xFF, 0xFF, 0xFF})
		}
	}
	return img
}

func assertPremultiplied(t *testing.T, name string, img *image.RGBA) {
	t.Helper()
	for i := 0; i < len(img.Pix); i += 4 {
		a := img.Pix[i+3]
		if img.Pix[i] > a || img.Pix[i+1] > a || img.Pix[i+2] > a {
			t.Fatalf("%s: pixel %d not premultiplied: %v", name, i/4, img.Pix[i:i+4])
		}
	}
}

func lit(img *image.RGBA, x, y int) bool { return img.RGBAAt(x, y).A != 0 }

func TestGlowSpreadsBeyondTheShape(t *testing.T) {
	src := block()
	g := Glow(src, 6, color.RGBA{0xFF, 0x2D, 0x95, 0xC0})
	assertPremultiplied(t, "glow", g)
	if !lit(g, 12, 15) || !lit(g, 20, 10) {
		t.Fatal("glow does not reach past the shape's edges")
	}
	if lit(g, 1, 1) {
		t.Fatal("glow reaches the far corner")
	}
	if src.RGBAAt(12, 15).A != 0 {
		t.Fatal("Glow modified its source")
	}
}

func TestOutlineGrowsByRadius(t *testing.T) {
	o := Outline(block(), 2, color.RGBA{0, 0, 0, 0xFF})
	if !lit(o, 13, 15) || lit(o, 12, 15) {
		t.Fatal("outline should extend exactly 2px left of the shape")
	}
	if !lit(o, 20, 19) || lit(o, 20, 20) {
		t.Fatal("outline should extend exactly 2px below the shape")
	}
}

func TestChromaGhostsSitEitherSide(t *testing.T) {
	left, right := color.RGBA{0xFF, 0x20, 0x40, 0xFF}, color.RGBA{0x80, 0x40, 0xFF, 0xFF}
	c := Chroma(block(), 2, left, right)
	assertPremultiplied(t, "chroma", c)
	if got := c.RGBAAt(13, 15); got != left {
		t.Fatalf("left fringe = %v, want %v", got, left)
	}
	if got := c.RGBAAt(26, 15); got != right {
		t.Fatalf("right fringe = %v, want %v", got, right)
	}
}

func TestTearShiftsBandsAndIsDeterministic(t *testing.T) {
	src := block()
	if string(Tear(src, 0, 9, 8).Pix) != string(src.Pix) {
		t.Fatal("zero tear changed the layer")
	}
	a := Tear(src, 1, 9, 8)
	if string(a.Pix) != string(Tear(src, 1, 9, 8).Pix) {
		t.Fatal("tear not deterministic for a seed")
	}
	changed := false
	for seed := uint32(0); seed < 20 && !changed; seed++ {
		changed = string(Tear(src, 1, seed, 8).Pix) != string(src.Pix)
	}
	if !changed {
		t.Fatal("full tear never moved a band")
	}
}

func TestCollapsePhases(t *testing.T) {
	src := block()
	flash := color.RGBA{0xFF, 0xF4, 0xE0, 0xFF}
	if Collapse(src, 0, flash) != src {
		t.Fatal("progress 0 should return the source itself")
	}
	// Squashing: the bar's height shrinks toward the centre line.
	mid := Collapse(src, 0.4, flash)
	rows := 0
	for y := 0; y < 30; y++ {
		if lit(mid, 20, y) {
			rows++
		}
	}
	if rows == 0 || rows >= 6 {
		t.Fatalf("squashed bar spans %d rows, want fewer than 6 and some", rows)
	}
	// The line: a single bright row through the middle.
	line := Collapse(src, 0.6, flash)
	if !lit(line, 20, 15) || lit(line, 20, 14) || lit(line, 20, 16) {
		t.Fatal("line phase should light only the middle row")
	}
	for i := 3; i < len(line.Pix); i += 4 {
		if a := line.Pix[i]; a != 0 && a != 255 {
			t.Fatalf("line has mid alpha %d; must stay binary", a)
		}
	}
	if Collapse(src, 1, flash).RGBAAt(20, 15).A != 0 {
		t.Fatal("progress 1 should be dark")
	}
}

func TestScanlinesDarkenEveryPitchAndRoll(t *testing.T) {
	cfg := ScanlinesConfig{Bounds: image.Rect(0, 0, 20, 60), Pitch: 3, Darkness: 0x60, Roll: 2 * time.Second}
	still := Scanlines(cfg, time.Time{}).Image.(*image.RGBA)
	for y := 0; y < 60; y++ {
		want := uint8(0)
		if y%3 == 2 {
			want = 0x60
		}
		if got := still.RGBAAt(5, y).A; got != want {
			t.Fatalf("row %d alpha %d, want %d", y, got, want)
		}
	}
	t0 := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	rolled := Scanlines(cfg, t0.Add(time.Second)).Image.(*image.RGBA)
	if string(rolled.Pix) == string(still.Pix) {
		t.Fatal("rolling band never lifted a scanline")
	}
}

func TestEffectsLeaveEmptyLayersEmpty(t *testing.T) {
	empty := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for name, img := range map[string]*image.RGBA{
		"glow":     Glow(empty, 3, color.RGBA{255, 0, 0, 255}),
		"outline":  Outline(empty, 1, color.RGBA{0, 0, 0, 255}),
		"chroma":   Chroma(empty, 1, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}),
		"tear":     Tear(empty, 1, 1, 4),
		"collapse": Collapse(empty, texteffect.Progress(0.3), color.RGBA{255, 255, 255, 255}),
	} {
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] != 0 {
				t.Fatalf("%s drew on an empty layer", name)
			}
		}
	}
}
