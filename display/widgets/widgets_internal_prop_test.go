package widgets

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"pgregory.net/rapid"
)

// ---------------------------------------------------------------------------
// --- From: placement_prop_test.go ---
// ---------------------------------------------------------------------------

// For any LayoutBridge with content area (originX, originY, width, height) and for any
// element dimensions (elemW, elemH):
// - PlaceTopRight SHALL return a rectangle with Max.X = originX + width and Min.Y = originY.
// - PlaceBottom SHALL return a rectangle with Min.X = originX, Max.X = originX + width, and Max.Y = originY + height.
// - PlaceBottomRight SHALL return a rectangle with Max.X = originX + width and Max.Y = originY + height.
// - When elemW > width or elemH > height, all placement functions SHALL return image.Rectangle{}.

// genBridge generates a LayoutBridge with random panel dimensions.
func genBridge(t *rapid.T) layout.LayoutCalculator {
	pixelWidth := rapid.IntRange(20, 800).Draw(t, "pixelWidth")
	pixelHeight := rapid.IntRange(20, 480).Draw(t, "pixelHeight")

	hints := textlayout.TextHints{
		PixelWidth:   pixelWidth,
		PixelHeight:  pixelHeight,
	}
	cfg := layout.BridgeConfig{}
	return layout.NewLayoutBridge(hints, cfg)
}

// TestProperty15_PlaceTopRight_Anchors verifies that PlaceTopRight returns a rectangle
// with Max.X = originX + width and Min.Y = originY for any fitting element.
func TestProperty15_PlaceTopRight_Anchors(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		bridge := genBridge(rt)

		w := bridge.AvailableContentWidth()
		h := bridge.AvailableContentHeight()
		if w <= 0 || h <= 0 {
			return // skip degenerate panels with no content area
		}

		elemW := rapid.IntRange(1, w).Draw(rt, "elemW")
		elemH := rapid.IntRange(1, h).Draw(rt, "elemH")

		wx, wy := bridge.ContentOrigin()
		originX, originY := int(wx), int(wy)
		got := PlaceTopRight(bridge, elemW, elemH)

		if got.Max.X != originX+w {
			t.Fatalf("PlaceTopRight(%d, %d): Max.X = %d, want %d (originX=%d, width=%d)",
				elemW, elemH, got.Max.X, originX+w, originX, w)
		}
		if got.Min.Y != originY {
			t.Fatalf("PlaceTopRight(%d, %d): Min.Y = %d, want %d (originY=%d)",
				elemW, elemH, got.Min.Y, originY, originY)
		}
	})
}

// TestProperty15_PlaceBottom_Anchors verifies that PlaceBottom returns a rectangle
// with Min.X = originX, Max.X = originX + width, and Max.Y = originY + height.
func TestProperty15_PlaceBottom_Anchors(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		bridge := genBridge(rt)

		w := bridge.AvailableContentWidth()
		h := bridge.AvailableContentHeight()
		if w <= 0 || h <= 0 {
			return // skip degenerate panels
		}

		elemH := rapid.IntRange(1, h).Draw(rt, "elemH")

		wx, wy := bridge.ContentOrigin()
		originX, originY := int(wx), int(wy)
		got := PlaceBottom(bridge, elemH)

		if got.Min.X != originX {
			t.Fatalf("PlaceBottom(%d): Min.X = %d, want %d (originX=%d)",
				elemH, got.Min.X, originX, originX)
		}
		if got.Max.X != originX+w {
			t.Fatalf("PlaceBottom(%d): Max.X = %d, want %d (originX=%d, width=%d)",
				elemH, got.Max.X, originX+w, originX, w)
		}
		if got.Max.Y != originY+h {
			t.Fatalf("PlaceBottom(%d): Max.Y = %d, want %d (originY=%d, height=%d)",
				elemH, got.Max.Y, originY+h, originY, h)
		}
	})
}

// TestProperty15_PlaceBottomRight_Anchors verifies that PlaceBottomRight returns a
// rectangle with Max.X = originX + width and Max.Y = originY + height.
func TestProperty15_PlaceBottomRight_Anchors(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		bridge := genBridge(rt)

		w := bridge.AvailableContentWidth()
		h := bridge.AvailableContentHeight()
		if w <= 0 || h <= 0 {
			return // skip degenerate panels
		}

		elemW := rapid.IntRange(1, w).Draw(rt, "elemW")
		elemH := rapid.IntRange(1, h).Draw(rt, "elemH")

		wx, wy := bridge.ContentOrigin()
		originX, originY := int(wx), int(wy)
		got := PlaceBottomRight(bridge, elemW, elemH)

		if got.Max.X != originX+w {
			t.Fatalf("PlaceBottomRight(%d, %d): Max.X = %d, want %d (originX=%d, width=%d)",
				elemW, elemH, got.Max.X, originX+w, originX, w)
		}
		if got.Max.Y != originY+h {
			t.Fatalf("PlaceBottomRight(%d, %d): Max.Y = %d, want %d (originY=%d, height=%d)",
				elemW, elemH, got.Max.Y, originY+h, originY, h)
		}
	})
}

// TestProperty15_Overflow_ReturnsZero verifies that when element dimensions exceed
// the content area, all placement functions return image.Rectangle{}.
func TestProperty15_Overflow_ReturnsZero(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		bridge := genBridge(rt)

		w := bridge.AvailableContentWidth()
		h := bridge.AvailableContentHeight()
		if w <= 0 || h <= 0 {
			return // skip degenerate panels
		}

		// Generate element dimensions where at least one exceeds the content area.
		overflowWidth := rapid.Bool().Draw(rt, "overflowWidth")
		var elemW, elemH int
		if overflowWidth {
			elemW = rapid.IntRange(w+1, w+200).Draw(rt, "elemW")
			elemH = rapid.IntRange(1, h+200).Draw(rt, "elemH")
		} else {
			elemW = rapid.IntRange(1, w+200).Draw(rt, "elemW")
			elemH = rapid.IntRange(h+1, h+200).Draw(rt, "elemH")
		}

		zero := image.Rectangle{}

		gotTopRight := PlaceTopRight(bridge, elemW, elemH)
		if gotTopRight != zero {
			t.Fatalf("PlaceTopRight(%d, %d) with content %dx%d = %v, want empty rect",
				elemW, elemH, w, h, gotTopRight)
		}

		gotBottom := PlaceBottom(bridge, elemH)
		// PlaceBottom only checks height overflow
		if elemH > h {
			if gotBottom != zero {
				t.Fatalf("PlaceBottom(%d) with content height %d = %v, want empty rect",
					elemH, h, gotBottom)
			}
		}

		gotBottomRight := PlaceBottomRight(bridge, elemW, elemH)
		if gotBottomRight != zero {
			t.Fatalf("PlaceBottomRight(%d, %d) with content %dx%d = %v, want empty rect",
				elemW, elemH, w, h, gotBottomRight)
		}
	})
}
