package odometer

import "testing"

// figures returns the (digit, next, roll) of every number wheel.
func figures(cfg Config, v float64) [][3]float64 {
	var out [][3]float64
	for _, w := range layoutWheels(cfg, v) {
		if w.static == 0 {
			out = append(out, [3]float64{float64(w.digit), float64(w.next), w.roll})
		}
	}
	return out
}

func TestWrapRollsBothWheelsToZero(t *testing.T) {
	cfg := Config{Digits: 2, Wrap: 60}
	got := figures(cfg, 59.5) // seconds 59, halfway to 00
	want := [][3]float64{{5, 0, 0.5}, {9, 0, 0.5}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("59.5 wrap 60 = %v, want %v", got, want)
	}
}

func TestWrapHoldsWheelsThatDoNotChange(t *testing.T) {
	cfg := Config{Digits: 2, Wrap: 24}
	got := figures(cfg, 12.5) // 12 -> 13: only the ones wheel turns
	if got[0][2] != 0 || got[1][2] != 0.5 || got[1][1] != 3 {
		t.Errorf("12.5 wrap 24 = %v, want tens still, ones 2->3 at 0.5", got)
	}
}

func TestWrapToRestartsAboveZero(t *testing.T) {
	cfg := Config{Digits: 2, BlankLeading: true, Wrap: 13, WrapTo: 1}
	got := figures(cfg, 12.5) // 12 -> 1
	want := [][3]float64{{1, 0, 0.5}, {2, 1, 0.5}}
	if got[0] != want[0] || got[1] != want[1] {
		t.Errorf("12.5 wrap 13 to 1 = %v, want %v", got, want)
	}
}

func TestNoWrapMatchesPlainCarry(t *testing.T) {
	got := figures(Config{Digits: 2}, 9.5) // 09 -> 10
	if got[0][1] != 1 || got[0][2] != 0.5 || got[1][1] != 0 || got[1][2] != 0.5 {
		t.Errorf("9.5 = %v, want tens 0->1 and ones 9->0 both at 0.5", got)
	}
}
