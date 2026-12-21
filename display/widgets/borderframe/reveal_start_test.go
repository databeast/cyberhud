package borderframe

import "testing"

// The perimeter runs clockwise from the top-left tile: top edge, right edge
// without corners, bottom edge, left edge without corners. Each origin must
// land on its own corner tile.
func TestRevealStartIndexIsTheCornerTile(t *testing.T) {
	const cols, rows = 5, 4
	want := map[Corner]int{
		TopLeft:     0,
		TopRight:    cols - 1,
		BottomRight: cols + rows - 2,
		BottomLeft:  2*cols + rows - 3,
	}
	for origin, idx := range want {
		if got := revealStartIndex(cols, rows, origin); got != idx {
			t.Errorf("revealStartIndex(%d, %d, %v) = %d, want %d", cols, rows, origin, got, idx)
		}
	}
}
