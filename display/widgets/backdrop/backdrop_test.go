package backdrop

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/widgets/gradient"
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

func TestGradientFillsAtIntensityBeneathText(t *testing.T) {
	cfg := GradientConfig{
		Bounds: image.Rect(10, 20, 74, 84),
		Style:  gradient.Linear,
		Angle:  90, // left to right
		Stops: []gradient.ColorStop{
			{Position: 0, Color: color.RGBA{255, 160, 0, 40}},
			{Position: 1, Color: color.RGBA{255, 160, 0, 120}},
		},
	}
	s := Gradient(cfg, t0)
	if s == nil || s.Z != -1 || s.Position != cfg.Bounds.Min {
		t.Fatalf("gradient backdrop must sit beneath the text at its bounds: %+v", s)
	}
	img := s.Image.(*image.RGBA)
	if img.Bounds().Dx() != 64 || img.Bounds().Dy() != 64 {
		t.Fatalf("image size %v", img.Bounds())
	}
	left, right := img.RGBAAt(0, 32), img.RGBAAt(63, 32)
	if left.A != 40 || right.A != 120 {
		t.Errorf("stop alpha is the intensity: left %d right %d", left.A, right.A)
	}
	if left.R > left.A || right.R > right.A {
		t.Errorf("pixels must be premultiplied: %v %v", left, right)
	}
	if Gradient(GradientConfig{Bounds: cfg.Bounds, Stops: cfg.Stops[:1]}, t0) != nil {
		t.Error("fewer than two stops gives nil")
	}
	if Gradient(GradientConfig{Stops: cfg.Stops}, t0) != nil {
		t.Error("empty bounds give nil")
	}
}

func TestGradientBreathes(t *testing.T) {
	cfg := GradientConfig{
		Bounds: image.Rect(0, 0, 32, 32),
		Stops: []gradient.ColorStop{
			{Position: 0, Color: color.RGBA{255, 160, 0, 200}},
			{Position: 1, Color: color.RGBA{255, 160, 0, 200}},
		},
		Breathe: 4 * time.Second,
	}
	alphaAt := func(at time.Time) uint8 { return Gradient(cfg, at).Image.(*image.RGBA).RGBAAt(5, 5).A }

	// t0 sits on a whole number of 4s cycles since the epoch, so it is the top of a breath.
	if a := alphaAt(time.Time{}); a != 200 {
		t.Errorf("zero time is the settled frame at full intensity, got %d", a)
	}
	if a := alphaAt(t0); a != 200 {
		t.Errorf("top of the breath is full intensity, got %d", a)
	}
	if a := alphaAt(t0.Add(2 * time.Second)); a != 100 {
		t.Errorf("bottom of the breath dims by the default depth (0.5), got %d", a)
	}
	if a, b := alphaAt(t0.Add(time.Second)), alphaAt(t0.Add(3*time.Second)); a != b || a <= 100 || a >= 200 {
		t.Errorf("the breath is a smooth, symmetric dip: %d and %d", a, b)
	}
	if alphaAt(t0.Add(4*time.Second)) != 200 {
		t.Error("breathing is periodic")
	}

	cfg.Breathe = 0
	if alphaAt(t0.Add(2*time.Second)) != 200 {
		t.Error("a still gradient ignores the instant")
	}
}

func TestDissolvedGradientDensityFollowsBrightness(t *testing.T) {
	cfg := GradientConfig{
		Bounds: image.Rect(0, 0, 64, 64),
		Style:  gradient.Linear,
		Angle:  90,
		Stops: []gradient.ColorStop{
			{Position: 0, Color: color.RGBA{255, 255, 255, 0}},
			{Position: 1, Color: color.RGBA{255, 255, 255, 255}},
		},
		Dissolve: true,
	}
	img := Gradient(cfg, t0).Image.(*image.RGBA)
	lit := func(x0, x1 int) (n int) {
		for y := 0; y < 64; y++ {
			for x := x0; x < x1; x++ {
				a := img.RGBAAt(x, y).A
				if a != 0 && a != 255 {
					t.Fatalf("dissolved gradient has mid alpha %d", a)
				}
				if a == 255 {
					n++
				}
			}
		}
		return n
	}
	dim, bright := lit(0, 16), lit(48, 64)
	if dim >= bright || bright == 0 {
		t.Errorf("dot density should rise with brightness: dim %d, bright %d", dim, bright)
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
