package backdrop

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func horizonCfg() HorizonConfig {
	return HorizonConfig{
		Bounds:    image.Rect(0, 0, 160, 120),
		Grid:      color.RGBA{0xFF, 0x2D, 0x95, 0x90},
		SunTop:    color.RGBA{0xFF, 0xD8, 0x60, 0xA0},
		SunBottom: color.RGBA{0xFF, 0x2D, 0x95, 0xA0},
		Speed:     1,
	}
}

func TestHorizonRollsAndSettles(t *testing.T) {
	cfg := horizonCfg()
	a := Horizon(cfg, t0).Image.(*image.RGBA)
	b := Horizon(cfg, t0.Add(300*time.Millisecond)).Image.(*image.RGBA)
	if string(a.Pix) == string(b.Pix) {
		t.Fatal("floor did not roll")
	}
	// The floor repeats every row (1s at Speed 1), so only the sun's stripe
	// drift tells two whole seconds apart; with the sun off they match.
	cfg.SunTop.A = 0
	c := Horizon(cfg, t0).Image.(*image.RGBA)
	d := Horizon(cfg, t0.Add(2*time.Second)).Image.(*image.RGBA)
	if string(c.Pix) != string(d.Pix) {
		t.Fatal("floor is not periodic in one row")
	}
	if Horizon(cfg, t0).Z != -1 {
		t.Fatal("backdrop must sit beneath the text plane")
	}
}

func TestHorizonSunAboveFloorBelow(t *testing.T) {
	cfg := horizonCfg()
	img := Horizon(cfg, time.Time{}).Image.(*image.RGBA)
	hy := int(float64(120) * defaultHorizon)
	// The sun's crown is centered above the horizon.
	if img.RGBAAt(80, hy-20).A == 0 {
		t.Error("no sun above the horizon at the center")
	}
	// Nothing is drawn in the top corners of the sky.
	if img.RGBAAt(2, 2).A != 0 || img.RGBAAt(157, 2).A != 0 {
		t.Error("sky corners should be empty")
	}
	// The bottom edge carries a floor row.
	lit := 0
	for y := 110; y < 120; y++ {
		if img.RGBAAt(5, y).A != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Error("no floor line near the bottom edge")
	}
}

func TestHorizonPremultipliedAndDissolveBinary(t *testing.T) {
	cfg := horizonCfg()
	img := Horizon(cfg, t0.Add(123*time.Millisecond)).Image.(*image.RGBA)
	for i := 0; i < len(img.Pix); i += 4 {
		a := img.Pix[i+3]
		if img.Pix[i] > a || img.Pix[i+1] > a || img.Pix[i+2] > a {
			t.Fatalf("pixel %d not premultiplied: %v", i/4, img.Pix[i:i+4])
		}
	}
	cfg.Dissolve = true
	img = Horizon(cfg, t0.Add(123*time.Millisecond)).Image.(*image.RGBA)
	for i := 3; i < len(img.Pix); i += 4 {
		if a := img.Pix[i]; a != 0 && a != 255 {
			t.Fatalf("dissolved horizon has mid alpha %d", a)
		}
	}
}
