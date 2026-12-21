package tests_test

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modes/wifi"
	"github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

func TestBuildViewWithHints_UsesMonoFast128x64OnWaveshare13OLEDHat(t *testing.T) {
	t.Cleanup(func() {
		wifi.SetPolicy(source.DefaultPolicy())
	})
	wifi.SetPolicy(source.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 128, 64))
	hints.PanelProduct = "waveshare-1.3-oled-hat"
	hints.Capability = panelcap.MonoFast

	vd := wifi.BuildViewWithHints(hints)
	if vd.StyleReport.Name != "mono-fast-128x64" {
		t.Fatalf("StyleReport.Name = %q, want %q", vd.StyleReport.Name, "mono-fast-128x64")
	}
	if vd.Cursor.Active() {
		t.Fatalf("Cursor selects row %d, want no selection for non-navigable WiFi view", vd.Cursor.Row())
	}
	// The signal-forward layout composites everything as sprites and emits no
	// renderer text rows, so a populated Sprites slice (not Items) is the
	// evidence that the view rendered content.
	if len(vd.Sprites) == 0 {
		t.Fatal("expected at least one rendered sprite")
	}
}
