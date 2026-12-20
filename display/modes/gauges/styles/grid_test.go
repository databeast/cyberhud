package styles

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

func ofType(n int, t source.Type) []source.ResolvedGauge {
	out := make([]source.ResolvedGauge, n)
	for i := range out {
		out[i].Type = t
	}
	return out
}

func TestSolveGridHonorsFixedSides(t *testing.T) {
	cases := []struct {
		name               string
		n, wantC, wantR    int
		wantCols, wantRows int
	}{
		{"both", 5, 2, 2, 2, 2}, // fewer cells than gauges: the rest are not drawn
		{"columns", 5, 2, 0, 2, 3},
		{"columns past the count", 3, 8, 0, 3, 1},
		{"rows", 5, 0, 2, 3, 2},
		{"rows past the count", 3, 0, 8, 1, 3},
	}
	for _, c := range cases {
		cols, rows := solveGrid(ofType(c.n, source.Linear), 240, 240, 1, c.wantC, c.wantR)
		if cols != c.wantCols || rows != c.wantRows {
			t.Errorf("%s: %dx%d, want %dx%d", c.name, cols, rows, c.wantCols, c.wantRows)
		}
	}
}

// Left to itself the layout gives wide bars a column each and round gauges a
// grid, and always room for every gauge.
func TestSolveGridAuto(t *testing.T) {
	cols, rows := solveGrid(ofType(4, source.Linear), 240, 240, 1, 0, 0)
	if cols != 1 || rows != 4 {
		t.Errorf("four bars on a square panel: %dx%d, want 1x4", cols, rows)
	}
	cols, rows = solveGrid(ofType(4, source.Ring), 240, 240, 1, 0, 0)
	if cols != 2 || rows != 2 {
		t.Errorf("four rings on a square panel: %dx%d, want 2x2", cols, rows)
	}
	for n := 1; n <= source.MaxGauges; n++ {
		cols, rows := solveGrid(ofType(n, source.Arc), 128, 64, 1, 0, 0)
		if cols*rows < n {
			t.Fatalf("%d gauges got a %dx%d grid", n, cols, rows)
		}
	}
}
