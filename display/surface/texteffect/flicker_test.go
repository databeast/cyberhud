package texteffect

import "testing"

func TestFlickerEndsSteady(t *testing.T) {
	for _, p := range []Progress{flickerSteady, 0.9, 1, 2} {
		if f := Flicker(p, 7); f != Visible {
			t.Errorf("Flicker(%v) = %v, want Visible", p, f)
		}
	}
}

func TestFlickerStutters(t *testing.T) {
	var lit, dark int
	for i := 0; i < flickerSlots; i++ {
		p := Progress(float64(i) / flickerSlots * flickerSteady)
		switch Flicker(p, 0xBEEF) {
		case Visible:
			lit++
		case Gone:
			dark++
		}
	}
	if lit == 0 || dark == 0 {
		t.Fatalf("strike never stuttered: %d lit, %d dark slots", lit, dark)
	}
}

func TestFlickerDeterministic(t *testing.T) {
	for i := 0; i < 50; i++ {
		p := Progress(float64(i) / 50)
		if Flicker(p, 42) != Flicker(p, 42) {
			t.Fatalf("Flicker(%v, 42) not deterministic", p)
		}
	}
}
