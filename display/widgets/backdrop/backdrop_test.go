package backdrop

import (
	"image"
	"image/color"
	"testing"
	"time"
)

var t0 = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func litCount(img *image.RGBA) (n int) {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			n++
		}
	}
	return n
}

func TestGridDriftsAndWraps(t *testing.T) {
	cfg := GridConfig{Bounds: image.Rect(0, 0, 64, 64), Spacing: 16, DriftX: 4, DriftY: 2, Color: color.RGBA{255, 160, 0, 60}}
	a := Grid(cfg, t0).Image.(*image.RGBA)
	b := Grid(cfg, t0.Add(500*time.Millisecond)).Image.(*image.RGBA)
	if string(a.Pix) == string(b.Pix) {
		t.Fatal("grid did not move")
	}
	// One full period on both axes (16/4=4s, 16/2=8s) returns to the same frame.
	c := Grid(cfg, t0.Add(8*time.Second)).Image.(*image.RGBA)
	if string(a.Pix) != string(c.Pix) {
		t.Fatal("grid is not periodic in its spacing")
	}
	if Grid(cfg, t0).Z != -1 {
		t.Fatal("backdrop must sit beneath the text plane")
	}
}

func TestGridIsFaintAndDissolveIsBinary(t *testing.T) {
	cfg := GridConfig{Bounds: image.Rect(0, 0, 64, 64), DriftX: 3, Color: color.RGBA{255, 160, 0, 60}}
	img := Grid(cfg, t0.Add(333*time.Millisecond)).Image.(*image.RGBA)
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] > 60 {
			t.Fatalf("grid alpha %d exceeds its intensity", img.Pix[i])
		}
	}
	cfg.Dissolve = true
	img = Grid(cfg, t0.Add(333*time.Millisecond)).Image.(*image.RGBA)
	for i := 3; i < len(img.Pix); i += 4 {
		if a := img.Pix[i]; a != 0 && a != 255 {
			t.Fatalf("dissolved grid has mid alpha %d", a)
		}
	}
	if n := litCount(img); n == 0 || n > 64*64/3 {
		t.Fatalf("dissolved grid lit %d pixels; want sparse dots", n)
	}
}

func TestShimmerTwinklesDeterministically(t *testing.T) {
	cfg := ShimmerConfig{Bounds: image.Rect(0, 0, 120, 120), Color: color.RGBA{255, 230, 200, 160}, Seed: 7}
	a := Shimmer(cfg, t0).Image.(*image.RGBA)
	if string(a.Pix) != string(Shimmer(cfg, t0).Image.(*image.RGBA).Pix) {
		t.Fatal("shimmer not deterministic")
	}
	b := Shimmer(cfg, t0.Add(400*time.Millisecond)).Image.(*image.RGBA)
	if string(a.Pix) == string(b.Pix) {
		t.Fatal("shimmer did not change over time")
	}
	cells := (120 / 6) * (120 / 6)
	if n := litCount(a); n == 0 || n > cells {
		t.Fatalf("shimmer lit %d pixels; want at most one per cell (%d)", n, cells)
	}
	cfg.Dissolve = true
	d := Shimmer(cfg, t0).Image.(*image.RGBA)
	for i := 3; i < len(d.Pix); i += 4 {
		if v := d.Pix[i]; v != 0 && v != 255 {
			t.Fatalf("dissolved shimmer has mid alpha %d", v)
		}
	}
}

func TestZeroTimeIsSettled(t *testing.T) {
	g := GridConfig{Bounds: image.Rect(0, 0, 32, 32), DriftX: 5, Color: color.RGBA{255, 255, 255, 80}}
	if string(Grid(g, time.Time{}).Image.(*image.RGBA).Pix) != string(Grid(g, time.Time{}).Image.(*image.RGBA).Pix) {
		t.Fatal("zero time must give one fixed frame")
	}
	if Grid(GridConfig{}, t0) != nil || Shimmer(ShimmerConfig{}, t0) != nil {
		t.Fatal("empty bounds must give nil")
	}
}
