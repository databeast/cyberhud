package region

import (
	"image"
	"testing"
)

func TestPresetRectsTileTheScreen(t *testing.T) {
	sizes := []image.Point{image.Pt(480, 800), image.Pt(800, 480), image.Pt(240, 240), image.Pt(131, 77)}
	wantCount := map[Preset]int{
		PresetFull:             1,
		PresetTwoHorizontal:    2,
		PresetTwoVertical:      2,
		PresetThreeLargeTop:    3,
		PresetThreeLargeBottom: 3,
		PresetThreeLargeLeft:   3,
		PresetThreeLargeRight:  3,
		PresetFourCross:        4,
		PresetFourColumn:       4,
	}
	for _, p := range allPresets {
		for _, size := range sizes {
			rects, err := p.Rects(size)
			if err != nil {
				t.Fatalf("%s on %v: %v", p, size, err)
			}
			if len(rects) != wantCount[p] {
				t.Errorf("%s on %v: got %d panes, want %d", p, size, len(rects), wantCount[p])
			}
			screen := image.Rect(0, 0, size.X, size.Y)
			area := 0
			for i, r := range rects {
				if !r.In(screen) {
					t.Errorf("%s on %v: pane %d %v outside the screen", p, size, i, r)
				}
				for j := 0; j < i; j++ {
					if !r.Intersect(rects[j]).Empty() {
						t.Errorf("%s on %v: panes %d and %d overlap", p, size, j, i)
					}
				}
				area += r.Dx() * r.Dy()
			}
			if area != size.X*size.Y {
				t.Errorf("%s on %v: panes cover %d pixels, want %d", p, size, area, size.X*size.Y)
			}
		}
	}
}

func TestPresetRectsGeometry(t *testing.T) {
	size := image.Pt(100, 100)
	cases := map[Preset][]image.Rectangle{
		PresetFull:          {image.Rect(0, 0, 100, 100)},
		PresetTwoHorizontal: {image.Rect(0, 0, 50, 100), image.Rect(50, 0, 100, 100)},
		PresetTwoVertical:   {image.Rect(0, 0, 100, 50), image.Rect(0, 50, 100, 100)},
		PresetThreeLargeTop: {image.Rect(0, 0, 100, 50), image.Rect(0, 50, 50, 100), image.Rect(50, 50, 100, 100)},
		PresetThreeLargeBottom: {
			image.Rect(0, 0, 50, 50), image.Rect(50, 0, 100, 50), image.Rect(0, 50, 100, 100),
		},
		PresetThreeLargeLeft: {
			image.Rect(0, 0, 50, 100), image.Rect(50, 0, 100, 50), image.Rect(50, 50, 100, 100),
		},
		PresetThreeLargeRight: {
			image.Rect(0, 0, 50, 50), image.Rect(50, 0, 100, 100), image.Rect(0, 50, 50, 100),
		},
		PresetFourCross: {
			image.Rect(0, 0, 50, 50), image.Rect(50, 0, 100, 50),
			image.Rect(0, 50, 50, 100), image.Rect(50, 50, 100, 100),
		},
		PresetFourColumn: {
			image.Rect(0, 0, 25, 100), image.Rect(25, 0, 50, 100),
			image.Rect(50, 0, 75, 100), image.Rect(75, 0, 100, 100),
		},
	}
	for p, want := range cases {
		got, err := p.Rects(size)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", p, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s pane %d: got %v, want %v", p, i, got[i], want[i])
			}
		}
	}
}

func TestPresetOddSizeGivesExtraPixelToLastPane(t *testing.T) {
	got, err := PresetTwoHorizontal.Rects(image.Pt(5, 3))
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Dx() != 2 || got[1].Dx() != 3 {
		t.Errorf("got widths %d and %d, want 2 and 3", got[0].Dx(), got[1].Dx())
	}
}

func TestPresetRectsTooSmall(t *testing.T) {
	if _, err := PresetFourColumn.Rects(image.Pt(3, 10)); err == nil {
		t.Error("4-column on a 3 pixel wide screen: want an error")
	}
	if _, err := PresetTwoVertical.Rects(image.Pt(10, 1)); err == nil {
		t.Error("2-vertical on a 1 pixel high screen: want an error")
	}
}

func TestParsePreset(t *testing.T) {
	p, err := ParsePreset("  4-Cross ")
	if err != nil || p != PresetFourCross {
		t.Errorf("got %q, %v", p, err)
	}
	if _, err := ParsePreset("5-spiral"); err == nil {
		t.Error("unknown preset: want an error")
	}
	if len(PresetNames()) != len(allPresets) {
		t.Errorf("PresetNames has %d entries, want %d", len(PresetNames()), len(allPresets))
	}
}
