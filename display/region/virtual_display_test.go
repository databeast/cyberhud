package region

import (
	"image"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

func TestNewVirtualDisplayNormalizesOriginAndRejectsEmpty(t *testing.T) {
	vd, err := NewVirtualDisplay(image.Rect(10, 20, 30, 60))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := vd.Bounds(), image.Rect(0, 0, 20, 40); got != want {
		t.Fatalf("bounds %v, want %v", got, want)
	}
	if vd.FrameBuffer().Bounds() != vd.Bounds() {
		t.Fatalf("framebuffer %v does not match bounds %v", vd.FrameBuffer().Bounds(), vd.Bounds())
	}

	for name, r := range map[string]image.Rectangle{
		"zero width":  image.Rect(0, 0, 0, 5),
		"zero height": image.Rect(0, 0, 5, 0),
		"inverted":    image.Rect(5, 5, 0, 0),
	} {
		// image.Rect canonicalizes inverted rectangles, so build it literally.
		if name == "inverted" {
			r = image.Rectangle{Min: image.Pt(5, 5), Max: image.Pt(0, 0)}
		}
		if _, err := NewVirtualDisplay(r); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

// declared returns s with a capability, MonoSlow when it has none. Every screen
// that reaches NewVirtualDisplayFromScreens must declare one, so tests build
// their screens through this.
func declared(s ScreenPosition) ScreenPosition {
	if !s.Capability.Valid() {
		s.Capability = panelcap.MonoSlow
	}
	return s
}

func TestNewVirtualDisplayFromScreensUsesFarthestEdges(t *testing.T) {
	vd, err := NewVirtualDisplayFromScreens([]ScreenPosition{
		declared(ScreenPosition{Name: "a", Bounds: image.Rect(0, 0, 100, 50)}),
		declared(ScreenPosition{Name: "b", Bounds: image.Rect(120, 10, 200, 90)}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := vd.Bounds(), image.Rect(0, 0, 200, 90); got != want {
		t.Fatalf("bounds %v, want %v", got, want)
	}
}

func TestNewVirtualDisplayFromScreensErrors(t *testing.T) {
	if _, err := NewVirtualDisplayFromScreens(nil); err == nil {
		t.Error("no screens: expected an error")
	}
	_, err := NewVirtualDisplayFromScreens([]ScreenPosition{
		declared(ScreenPosition{Name: "ok", Bounds: image.Rect(0, 0, 10, 10)}),
		declared(ScreenPosition{Name: "flat", Bounds: image.Rect(0, 0, 10, 0)}),
	})
	if err == nil {
		t.Fatal("zero-height screen: expected an error")
	}
	if want := `"flat"`; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q should name the offending screen %s", err, want)
	}
}

func TestNewVirtualDisplayFromScreensRejectsUnsetCapability(t *testing.T) {
	_, err := NewVirtualDisplayFromScreens([]ScreenPosition{
		declared(ScreenPosition{Name: "ok", Bounds: image.Rect(0, 0, 10, 10)}),
		{Name: "bare", Bounds: image.Rect(10, 0, 20, 10)},
	})
	if err == nil {
		t.Fatal("screen without a capability: expected an error")
	}
	if want := `"bare"`; !strings.Contains(err.Error(), want) {
		t.Errorf("error %q should name the offending screen %s", err, want)
	}
}

func TestRegionInColorFastScreenResolvesColorFastWithoutProviderCapability(t *testing.T) {
	provider := func() textlayout.TextHints {
		h := textlayout.DefaultBase()
		h.Capability = panelcap.Unset // the driver reports no capability
		return h
	}
	bounds := image.Rect(0, 0, 100, 50)
	screens := []ScreenPosition{{Name: "main", Bounds: bounds, Capability: panelcap.ColorFast, HintProvider: provider}}
	r := NewRegionWithScreens("r", bounds, nil, screens, "", 0, 0)
	if got := r.TextHints().Capability; got != panelcap.ColorFast {
		t.Fatalf("capability = %v, want ColorFast", got)
	}
}

func TestSubImageIsZeroOriginAndSharesMemory(t *testing.T) {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 10, 10))
	sub := vd.SubImage(image.Rect(4, 3, 8, 7))

	if got, want := sub.Bounds(), image.Rect(0, 0, 4, 4); got != want {
		t.Fatalf("sub bounds %v, want %v", got, want)
	}
	sub.SetRGBA(0, 0, red)
	sub.SetRGBA(3, 3, blue)
	if got := vd.FrameBuffer().RGBAAt(4, 3); got != red {
		t.Errorf("write at sub (0,0) landed as %v at parent (4,3)", got)
	}
	if got := vd.FrameBuffer().RGBAAt(7, 6); got != blue {
		t.Errorf("write at sub (3,3) landed as %v at parent (7,6)", got)
	}
	if got := vd.FrameBuffer().RGBAAt(3, 3); got.A != 0 {
		t.Errorf("pixel outside the sub-image was touched: %v", got)
	}
}

func TestSubImageClampsToBoundsAndToleratesDisjointRects(t *testing.T) {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 10, 10))

	clamped := vd.SubImage(image.Rect(8, 8, 50, 50))
	if got, want := clamped.Bounds(), image.Rect(0, 0, 2, 2); got != want {
		t.Errorf("clamped bounds %v, want %v", got, want)
	}

	empty := vd.SubImage(image.Rect(100, 100, 120, 120))
	if !empty.Bounds().Empty() {
		t.Errorf("disjoint rect gave non-empty %v", empty.Bounds())
	}
}
