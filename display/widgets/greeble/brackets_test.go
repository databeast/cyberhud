package greeble

import (
	"image"
	"image/color"
	"testing"
	"time"
)

var t0 = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func lit(img *image.RGBA, x, y int) bool { return img.RGBAAt(x, y).A != 0 }

func countLit(img *image.RGBA) (n int) {
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			n++
		}
	}
	return n
}

func TestBracketsDrawFourCornersOnly(t *testing.T) {
	cfg := BracketsConfig{Bounds: image.Rect(0, 0, 100, 60), Inset: 2, Arm: 10, Color: color.RGBA{255, 160, 0, 40}}
	img := Brackets(cfg, time.Time{}).Image.(*image.RGBA)
	for _, p := range []image.Point{{2, 2}, {97, 2}, {2, 57}, {97, 57}, {11, 2}, {2, 11}} {
		if !lit(img, p.X, p.Y) {
			t.Errorf("expected bracket pixel at %v", p)
		}
	}
	for _, p := range []image.Point{{50, 2}, {2, 30}, {50, 30}, {12, 2}, {1, 1}} {
		if lit(img, p.X, p.Y) {
			t.Errorf("unexpected pixel at %v", p)
		}
	}
	// 4 corners x 2 arms x 10px, minus the 4 shared corner pixels.
	if n := countLit(img); n != 4*(2*10-1) {
		t.Errorf("lit %d pixels, want %d", n, 4*(2*10-1))
	}
	if a := img.RGBAAt(2, 2).A; a != 255 {
		t.Errorf("greebles must be opaque for 1-bit panels, alpha %d", a)
	}
}

func TestBracketsRetract(t *testing.T) {
	cfg := BracketsConfig{Bounds: image.Rect(0, 0, 100, 60), Arm: 12, Color: color.RGBA{255, 255, 255, 255}}
	full := countLit(Brackets(cfg, time.Time{}).Image.(*image.RGBA))
	cfg.Retract = 0.5
	half := countLit(Brackets(cfg, time.Time{}).Image.(*image.RGBA))
	cfg.Retract = 1
	gone := countLit(Brackets(cfg, time.Time{}).Image.(*image.RGBA))
	if !(full > half && half > gone && gone == 0) {
		t.Fatalf("retract not monotonic: full %d, half %d, gone %d", full, half, gone)
	}
}

func TestBracketsBreatheMovesAndZeroTimeIsStill(t *testing.T) {
	cfg := BracketsConfig{Bounds: image.Rect(0, 0, 120, 120), Arm: 20, Breathe: 3 * time.Second, Color: color.RGBA{255, 255, 255, 255}}
	a := countLit(Brackets(cfg, t0).Image.(*image.RGBA))
	b := countLit(Brackets(cfg, t0.Add(750*time.Millisecond)).Image.(*image.RGBA))
	if a == b {
		t.Fatal("breathing brackets did not change length")
	}
	if countLit(Brackets(cfg, time.Time{}).Image.(*image.RGBA)) != 4*(2*20-1) {
		t.Fatal("zero time must give the still arm length")
	}
	if Brackets(BracketsConfig{}, t0) != nil {
		t.Fatal("empty bounds must give nil")
	}
}
