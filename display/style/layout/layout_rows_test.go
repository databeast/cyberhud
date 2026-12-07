package layout_test

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"pgregory.net/rapid"
)

func region(w, h, pad int) layout.LayoutCalculator {
	return layout.NewLayoutBridge(textlayout.TextHints{PixelWidth: w, PixelHeight: h}, layout.BridgeConfig{PaddingPct: pad})
}

func TestMetricsAccessorsReportWhatTheyWereBuiltWith(t *testing.T) {
	m := layout.NewMetrics(6, 5, 10, "spleen-5x8")
	if m.Advance() != 6 || m.GlyphWidth() != 5 || m.RowHeight() != 10 || m.FontID() != "spleen-5x8" {
		t.Fatalf("metrics = %d/%d/%d/%q", m.Advance(), m.GlyphWidth(), m.RowHeight(), m.FontID())
	}
	if !m.Usable() {
		t.Error("positive advance and row height reported unusable")
	}
	for name, bad := range map[string]layout.Metrics{
		"zero value":      {},
		"no advance":      layout.NewMetrics(0, 5, 10, "x"),
		"no row height":   layout.NewMetrics(6, 5, 0, "x"),
		"negative values": layout.NewMetrics(-1, -1, -1, "x"),
	} {
		if bad.Usable() {
			t.Errorf("%s reported usable", name)
		}
	}
}

func TestMaxCharsIsContentWidthOverAdvance(t *testing.T) {
	lb := region(100, 50, 10) // 80px content width
	if got := lb.MaxChars(layout.NewMetrics(6, 5, 10, "")); got != 13 {
		t.Errorf("MaxChars = %d, want 13", got)
	}
	if got := lb.MaxChars(layout.NewMetrics(80, 80, 10, "")); got != 1 {
		t.Errorf("one glyph exactly the content width = %d, want 1", got)
	}
	if got := lb.MaxChars(layout.NewMetrics(81, 81, 10, "")); got != 0 {
		t.Errorf("glyph wider than the content = %d, want 0", got)
	}
	for _, m := range []layout.Metrics{{}, layout.NewMetrics(-3, 1, 10, "")} {
		if got := lb.MaxChars(m); got != 0 {
			t.Errorf("unusable metrics gave %d", got)
		}
	}
}

func TestNewLayoutBridgeClampsAndDerivesTheContentBox(t *testing.T) {
	cases := []struct {
		name          string
		w, h, pad     int
		ox, oy, cw, ch int
	}{
		{"no padding", 100, 50, 0, 0, 0, 100, 50},
		{"ten percent", 100, 50, 10, 10, 5, 80, 40},
		{"insets round down per axis", 100, 50, 7, 7, 3, 86, 44},
		{"negative padding is none", 100, 50, -20, 0, 0, 100, 50},
		{"fifty percent leaves nothing", 100, 50, 50, 50, 25, 0, 0},
		{"over fifty percent is clamped to fifty", 100, 50, 80, 50, 25, 0, 0},
		{"degenerate panel", 0, 0, 10, 0, 0, 0, 0},
	}
	for _, tc := range cases {
		lb := region(tc.w, tc.h, tc.pad)
		ox, oy := lb.ContentOrigin()
		if ox != tc.ox || oy != tc.oy || lb.AvailableContentWidth() != tc.cw || lb.AvailableContentHeight() != tc.ch {
			t.Errorf("%s: origin (%d,%d) content %dx%d; want (%d,%d) %dx%d", tc.name,
				ox, oy, lb.AvailableContentWidth(), lb.AvailableContentHeight(), tc.ox, tc.oy, tc.cw, tc.ch)
		}
	}
}

func TestContentCenterIsTheMiddleOfTheContentBox(t *testing.T) {
	cx, cy := region(100, 50, 10).ContentCenter() // origin (10,5), content 80x40
	if cx != 50 || cy != 25 {
		t.Errorf("center = (%d,%d), want (50,25)", cx, cy)
	}
	cx, cy = region(100, 50, 50).ContentCenter() // nothing left: collapses to the origin
	if cx != 50 || cy != 25 {
		t.Errorf("collapsed center = (%d,%d), want the origin (50,25)", cx, cy)
	}
	cx, cy = region(0, 0, 0).ContentCenter()
	if cx != 0 || cy != 0 {
		t.Errorf("empty panel center = (%d,%d)", cx, cy)
	}
}

func TestRemainingSpaceEdges(t *testing.T) {
	lb := region(100, 100, 0)
	m := layout.NewMetrics(6, 5, 10, "")
	cases := []struct {
		n    int
		m    layout.Metrics
		want int
	}{
		{0, m, 100}, {3, m, 70}, {10, m, 0}, {11, m, 0}, {-4, m, 100},
		{3, layout.Metrics{}, 0}, // no font: nothing is allocatable
	}
	for _, tc := range cases {
		if got := lb.RemainingSpace(tc.n, tc.m); got != tc.want {
			t.Errorf("RemainingSpace(%d) = %d, want %d", tc.n, got, tc.want)
		}
	}
}

func TestTTYToPixelAddsTheContentOrigin(t *testing.T) {
	lb := region(100, 100, 10) // origin (10,10)
	cases := []struct {
		x    layout.TTYX
		y    layout.TTYY
		want image.Point
	}{
		{0, 0, image.Pt(10, 10)},
		{5, 7, image.Pt(15, 17)},
		{-3, -2, image.Pt(7, 8)},
	}
	for _, tc := range cases {
		if got := lb.TTYToPixel(tc.x, tc.y); got != tc.want {
			t.Errorf("TTYToPixel(%d,%d) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
	if got := region(100, 100, 0).TTYToPixel(9, 4); got != image.Pt(9, 4) {
		t.Errorf("without padding the frames coincide, got %v", got)
	}
}

func TestLayoutRowsCentersEachRowWithItsOwnFont(t *testing.T) {
	lb := region(100, 100, 0)
	small := layout.NewMetrics(6, 5, 10, "small")
	big := layout.NewMetrics(12, 10, 20, "big")

	res := lb.LayoutRows([]layout.RowInput{
		{TextLen: 10, Font: small}, // (100-59)/2: nine 6px steps plus a 5px last glyph
		{TextLen: 4, Font: big},    // (100-46)/2: three 12px steps plus a 10px last glyph
		{TextLen: 50, Font: small}, // wider than the region: clamps to 0
	})

	if want := []layout.TTYX{20, 27, 0}; len(res.Offsets) != 3 || res.Offsets[0] != want[0] || res.Offsets[1] != want[1] || res.Offsets[2] != want[2] {
		t.Errorf("Offsets = %v, want %v", res.Offsets, want)
	}
	if want := []int{10, 20, 10}; len(res.RowHeights) != 3 || res.RowHeights[0] != want[0] || res.RowHeights[1] != want[1] || res.RowHeights[2] != want[2] {
		t.Errorf("RowHeights = %v, want %v", res.RowHeights, want)
	}
	if res.VisibleCount != 3 {
		t.Errorf("VisibleCount = %d, want all 3 rows", res.VisibleCount)
	}
}

func TestLayoutRowsVerticalSolutionMatchesFitRows(t *testing.T) {
	lb := region(100, 100, 0)
	m := layout.NewMetrics(6, 5, 20, "f")
	rows := []layout.RowInput{{TextLen: 3, Font: m}, {TextLen: 3, Font: m}, {TextLen: 3, Font: m}}

	res := lb.LayoutRows(rows)
	spacing, offsetY, visible := lb.FitRows(res.RowHeights)

	if res.Spacing != spacing || int(res.OffsetY) != offsetY || res.VisibleCount != visible {
		t.Errorf("LayoutRows = (%d,%d,%d), FitRows = (%d,%d,%d); the whole solution must come from FitRows",
			res.Spacing, res.OffsetY, res.VisibleCount, spacing, offsetY, visible)
	}
}

func TestLayoutRowsReportsHowManyRowsActuallyFit(t *testing.T) {
	lb := region(100, 50, 0)
	m := layout.NewMetrics(6, 5, 20, "f") // 50px holds two 20px rows (plus a spacer), not three
	rows := []layout.RowInput{{TextLen: 1, Font: m}, {TextLen: 1, Font: m}, {TextLen: 1, Font: m}}

	res := lb.LayoutRows(rows)
	if res.VisibleCount != 2 {
		t.Fatalf("VisibleCount = %d, want 2", res.VisibleCount)
	}
	if len(res.Offsets) != 3 || len(res.RowHeights) != 3 {
		t.Errorf("per-row slices are %d/%d long; they must still describe every input row", len(res.Offsets), len(res.RowHeights))
	}
}

func TestLayoutRowsNormalizesUnusableFonts(t *testing.T) {
	lb := region(100, 100, 0)
	res := lb.LayoutRows([]layout.RowInput{{TextLen: 4, Font: layout.Metrics{}}})

	if res.RowHeights[0] != 1 {
		t.Errorf("row height = %d, want it normalized to a positive 1", res.RowHeights[0])
	}
	if res.Offsets[0] != 48 { // (100 - 4*1)/2
		t.Errorf("offset = %d, want 48 using a 1px advance", res.Offsets[0])
	}
	if res.VisibleCount != 1 {
		t.Errorf("VisibleCount = %d", res.VisibleCount)
	}
}

func TestLayoutRowsWithNoRows(t *testing.T) {
	res := region(100, 100, 0).LayoutRows(nil)
	if len(res.Offsets) != 0 || len(res.RowHeights) != 0 || res.VisibleCount != 0 || res.Spacing != 0 || res.OffsetY != 0 {
		t.Fatalf("empty input produced %+v", res)
	}
}

func TestFitRowsBlockAlwaysFitsWhenMoreThanOneRowIsKept(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		h := rapid.IntRange(0, 400).Draw(rt, "panelHeight")
		heights := rapid.SliceOfN(rapid.IntRange(1, 60), 0, 8).Draw(rt, "rows")
		lb := region(100, h, 0)

		spacing, offset, visible := lb.FitRows(heights)

		if len(heights) == 0 {
			if spacing != 0 || offset != 0 || visible != 0 {
				rt.Fatalf("no rows gave (%d,%d,%d)", spacing, offset, visible)
			}
			return
		}
		if visible < 1 || visible > len(heights) {
			rt.Fatalf("visible %d outside [1,%d]", visible, len(heights))
		}
		if spacing < 0 || offset < 0 {
			rt.Fatalf("negative spacing %d or offset %d", spacing, offset)
		}
		if visible == 1 && spacing != 0 {
			rt.Fatalf("a single row has spacing %d", spacing)
		}
		block := spacing * (visible - 1)
		for _, rh := range heights[:visible] {
			block += rh
		}
		if visible > 1 && block > h {
			rt.Fatalf("kept %d rows into a block of %dpx on a %dpx panel", visible, block, h)
		}
		if block <= h && offset+block > h {
			rt.Fatalf("block of %dpx at offset %d runs past a %dpx panel", block, offset, h)
		}
		// Rows are only dropped from the end, and only when they genuinely do not fit.
		if visible < len(heights) {
			need := 0
			for _, rh := range heights[:visible+1] {
				need += rh
			}
			need += visible // one pixel between each of the visible+1 rows
			if need <= h {
				rt.Fatalf("dropped row %d although %d rows fit in %dpx", visible+1, visible+1, h)
			}
		}
	})
}
