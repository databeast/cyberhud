package ttf

import (
	"os"
	"testing"
)

// materialSymbolsTTF is the icon font gen-icons downloads into its cache
// (buildtools/internal/fetch).
const materialSymbolsTTF = "../../../.cache/icons/MaterialSymbolsOutlined.ttf"

// inkExtent returns the first/last inked row and column of a glyph.
func inkExtent(gd *GlyphData) (top, bottom, left, right int) {
	top, bottom, left, right = -1, -1, 32, -1
	for y, bits := range gd.Rows {
		if bits == 0 {
			continue
		}
		if top < 0 {
			top = y
		}
		bottom = y
		for x := 0; x < 32; x++ {
			if bits&(1<<uint(31-x)) != 0 {
				left, right = min(left, x), max(right, x)
			}
		}
	}
	return
}

// With BaselineEmBottom an icon keeps the padding it was designed with on
// every side: a square outline sits as far from the top and bottom of the
// cell as from the sides, and nothing is clipped.
func TestBaselineEmBottomCentersIconsInCell(t *testing.T) {
	f, err := os.Open(materialSymbolsTTF)
	if err != nil {
		t.Skipf("icon font not cached: %v", err)
	}
	defer f.Close()

	const (
		checkBoxOutlineBlank = 0xE835 // a hollow square, 3px from each edge at 24px
		modeFan              = 0xF168 // fills rows 2..21 at 24px
	)
	font, err := Parse(f, ParseConfig{
		Ranges:       []CodepointRange{{checkBoxOutlineBlank, checkBoxOutlineBlank}, {modeFan, modeFan}},
		TargetHeight: 24,
		Baseline:     BaselineEmBottom,
	})
	if err != nil {
		t.Fatal(err)
	}

	top, bottom, left, right := inkExtent(font.Glyphs[checkBoxOutlineBlank])
	if top != left || 23-bottom != 23-right || top != 23-bottom {
		t.Errorf("check box rows %d..%d cols %d..%d: want equal margins on all sides", top, bottom, left, right)
	}

	top, bottom, _, _ = inkExtent(font.Glyphs[modeFan])
	if top != 2 || bottom != 21 {
		t.Errorf("mode_fan rows %d..%d, want 2..21 (whole glyph, unclipped)", top, bottom)
	}
}
