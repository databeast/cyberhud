package cyberhudd

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/runtime/ui"
)

// TestIntegration_CycleAll19Modes_SetMode verifies that the core display
// modes can be constructed, activated and built through a display wired as
// the daemon wires its own (ui.NewDisplay with the registry's factory),
// switching one region through each in turn.
func TestIntegration_CycleAll19Modes_SetMode(t *testing.T) {
	const pw, ph = 240, 240
	bounds := image.Rect(0, 0, pw, ph)
	hints := func() textlayout.TextHints {
		h := textlayout.DefaultTextHints(bounds)
		h.Capability = panelcap.ColorFast
		return h
	}

	modeIDs := []string{
		"menu",
		"dashboard",
		"stemma",
		"gpio",
		"system",
		"systemd",
		"clock",
		"ticker",
		"image",
		"usb",
		"serial",
		"thermal",
		"gpio-control",
		"testpattern",
		"testfonts",
		"cycle",
		"attract_matrix",
		"zmq",
		"wifi",
	}

	d, err := ui.NewDisplay(region.PanelActivationConfig{
		Screens:     []region.ScreenPosition{{Bounds: bounds, HintProvider: hints, Capability: panelcap.ColorFast}},
		DefaultMode: modeIDs[0],
		AvailModes:  modeIDs,
	}, displaymodes.FactoryWithWarnings(nil), nil)
	if err != nil {
		t.Fatalf("NewDisplay: %v", err)
	}
	r := d.RegionManager.Regions()[0]

	for _, modeID := range modeIDs {
		t.Run(modeID, func(t *testing.T) {
			// No render loop runs, so the switch applies now.
			if _, err := d.RegionManager.Switch(r.Name(), modeapi.ModeID(modeID), modeapi.CauseConsole); err != nil {
				t.Fatalf("Switch(%q) error: %v", modeID, err)
			}
			inst := r.Instance()
			if inst == nil {
				t.Fatalf("Instance() is nil after switching to %q", modeID)
			}
			// BuildView must not panic.
			_ = inst.BuildView()
		})
	}

	// Deactivate the final instance to clean up any background goroutines.
	if inst := r.Instance(); inst != nil {
		inst.Deactivate()
	}
}
