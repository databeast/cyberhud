package odometer

import (
	"image"
	"testing"
)

func rolls(cfg Config, v float64) []float64 {
	var out []float64
	for _, w := range layoutWheels(cfg, v) {
		if w.static == 0 {
			out = append(out, w.roll)
		}
	}
	return out
}

func TestTextSettledValues(t *testing.T) {
	cfg := Config{Prefix: "UP ", Suffix: "s", Decimals: 1, Digits: 1}
	cases := map[float64]string{0: "UP 0.0s", 7.5: "UP 7.5s", 12.3: "UP 12.3s", -4: "UP 0.0s"}
	for v, want := range cases {
		if got := Text(cfg, v); got != want {
			t.Errorf("Text(%v) = %q, want %q", v, got, want)
		}
	}
	if got := Text(Config{Digits: 3, BlankLeading: true}, 7); got != "  7" {
		t.Errorf("blank leading = %q, want %q", got, "  7")
	}
	if got := Text(Config{Digits: 3}, 7); got != "007" {
		t.Errorf("zero leading = %q, want %q", got, "007")
	}
}

func TestLowestWheelRollsContinuously(t *testing.T) {
	cfg := Config{Decimals: 1, Digits: 1}
	r := rolls(cfg, 7.53) // 75.3 steps
	if r[1] < 0.29 || r[1] > 0.31 {
		t.Errorf("tenths wheel roll = %v, want 0.3", r[1])
	}
	if r[0] != 0 {
		t.Errorf("units wheel must hold while tenths is not at 9, roll %v", r[0])
	}
}

func TestCarryTurnsHigherWheelsOnlyAtNine(t *testing.T) {
	cfg := Config{Decimals: 1, Digits: 2}
	r := rolls(cfg, 9.95) // tenths at 9 rolling, units at 9: both carry into tens
	if r[0] < 0.49 || r[0] > 0.51 || r[1] < 0.49 || r[1] > 0.51 || r[2] < 0.49 || r[2] > 0.51 {
		t.Errorf("full carry rolls = %v, want all 0.5", r)
	}
	r = rolls(cfg, 8.95) // units at 8: tens must not move
	if r[0] != 0 || r[1] < 0.49 || r[1] > 0.51 {
		t.Errorf("partial carry rolls = %v, want tens 0, units 0.5", r)
	}
}

func TestExactValueIsNotMidRoll(t *testing.T) {
	for _, v := range []float64{0.1, 0.3, 7.5, 2.7, 10.2} {
		for _, r := range rolls(Config{Decimals: 1}, v) {
			if r != 0 {
				t.Fatalf("exact %v shows a wheel mid-roll (%v)", v, r)
			}
		}
	}
}

func TestRenderDrawsAndRollChangesPixels(t *testing.T) {
	cfg := Config{Bounds: image.Rect(0, 0, 80, 20), Prefix: "T+", Suffix: "s", Decimals: 1}
	a := Render(cfg, 4.2).Image.(*image.RGBA)
	b := Render(cfg, 4.25).Image.(*image.RGBA)
	if string(a.Pix) == string(b.Pix) {
		t.Fatal("a half-rolled wheel must look different from a settled one")
	}
	lit := 0
	for i := 3; i < len(a.Pix); i += 4 {
		if a.Pix[i] != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Fatal("nothing drawn")
	}
	if Render(Config{}, 1) != nil {
		t.Fatal("empty bounds must give nil")
	}
}
