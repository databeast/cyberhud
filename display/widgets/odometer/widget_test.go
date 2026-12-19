package odometer

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/widgets"
)

func TestWidgetRendersItsValueAndLabel(t *testing.T) {
	cfg := Config{Bounds: image.Rect(0, 0, 64, 16), Digits: 3}
	w := New(cfg, widgets.WithLabel("count"))
	zero := w.RenderFrame()
	if zero == nil || zero.Image == nil {
		t.Fatal("RenderFrame returned no sprite")
	}
	if zero.Label != "count" {
		t.Errorf("label = %q, want the WithLabel override", zero.Label)
	}

	w.SetValue(7)
	seven := Render(cfg, 7)
	got := w.RenderFrame()
	if string(got.Image.Pix) != string(seven.Image.Pix) {
		t.Error("the widget should draw what Render draws for its value")
	}
	if string(got.Image.Pix) == string(zero.Image.Pix) {
		t.Error("SetValue should change the frame")
	}

	narrow := cfg
	narrow.Digits = 1
	w.SetConfig(narrow)
	if string(w.RenderFrame().Image.Pix) == string(got.Image.Pix) {
		t.Error("SetConfig should change the frame")
	}
}

func TestWidgetWithEmptyBoundsDrawsNothingAndIsSlowSafe(t *testing.T) {
	w := New(Config{})
	if w.RenderFrame() != nil {
		t.Error("empty bounds should render no sprite")
	}
	if !w.SlowSafe() {
		t.Error("an odometer readout is slow-safe")
	}
}
