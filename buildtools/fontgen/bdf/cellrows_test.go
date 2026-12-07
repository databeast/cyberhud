package bdf

import (
	"strings"
	"testing"
)

// croppedBDF mimics cozette: a 13-row cell (ascent 10, descent 3) whose glyph
// bitmaps are cropped to their ink, positioned by BBX y-offsets.
const croppedBDF = `STARTFONT 2.1
FONT test
FONTBOUNDINGBOX 6 13 0 -3
STARTPROPERTIES 2
FONT_ASCENT 10
FONT_DESCENT 3
ENDPROPERTIES
CHARS 3
STARTCHAR n
ENCODING 110
DWIDTH 6 0
BBX 5 2 0 0
BITMAP
F8
88
ENDCHAR
STARTCHAR p
ENCODING 112
DWIDTH 6 0
BBX 5 2 0 -2
BITMAP
F8
80
ENDCHAR
STARTCHAR h
ENCODING 104
DWIDTH 6 0
BBX 5 9 0 0
BITMAP
80
80
80
80
80
80
80
80
F8
ENDCHAR
ENDFONT
`

// inkRows returns the first and last non-empty row of a cell.
func inkRows(cell []uint32) (int, int) {
	top, bot := -1, -1
	for i, r := range cell {
		if r != 0 {
			if top < 0 {
				top = i
			}
			bot = i
		}
	}
	return top, bot
}

func TestCellRowsPlacesGlyphsOnBaseline(t *testing.T) {
	f, err := Parse(strings.NewReader(croppedBDF))
	if err != nil {
		t.Fatal(err)
	}
	if f.Ascent != 10 {
		t.Fatalf("Ascent = %d, want 10 (FONT_ASCENT)", f.Ascent)
	}
	// Baseline is row 10 (ascent rows above it: 0..9).
	for _, tc := range []struct {
		ch       rune
		top, bot int
	}{
		{'n', 8, 9},   // sits on the baseline: bottom row is the last row above it
		{'p', 10, 11}, // descends below the baseline
		{'h', 1, 9},   // tall: top near the cell top, bottom on the baseline
	} {
		cell := f.CellRows(f.Glyphs[tc.ch], 13)
		if len(cell) != 13 {
			t.Fatalf("%q: cell has %d rows, want 13", tc.ch, len(cell))
		}
		if top, bot := inkRows(cell); top != tc.top || bot != tc.bot {
			t.Errorf("%q: ink rows %d..%d, want %d..%d", tc.ch, top, bot, tc.top, tc.bot)
		}
	}
}

func TestAscentFallsBackToBoundingBox(t *testing.T) {
	src := strings.Replace(croppedBDF, "FONT_ASCENT 10\n", "", 1)
	f, err := Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if f.Ascent != 10 { // 13 + (-3)
		t.Fatalf("Ascent = %d, want 10 from FONTBOUNDINGBOX", f.Ascent)
	}
}

func TestCellRowsWithoutAscentAnchorsTop(t *testing.T) {
	f := &Font{}
	cell := f.CellRows(Glyph{Height: 2, YOff: -2, Rows: []uint32{1, 1}}, 4)
	if top, bot := inkRows(cell); top != 0 || bot != 1 {
		t.Errorf("ink rows %d..%d, want 0..1", top, bot)
	}
}
