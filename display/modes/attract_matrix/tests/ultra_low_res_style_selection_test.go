package tests

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	_ "github.com/databeast/cyberhud/display/modes/attract_geometric"
	_ "github.com/databeast/cyberhud/display/modes/attract_matrix"
	_ "github.com/databeast/cyberhud/display/modes/attract_particles"
	_ "github.com/databeast/cyberhud/display/modes/attract_plasma"
	_ "github.com/databeast/cyberhud/display/modes/attract_shapes"
	_ "github.com/databeast/cyberhud/display/modes/attract_starfield"
	_ "github.com/databeast/cyberhud/display/modes/attract_waveform"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

type styleCase struct {
	name       string
	modeID     string
	capability panelcap.Capability
	wantStyle  string
}

func TestAttractModes_16x8StyleResolution(t *testing.T) {
	runUltraLowResStyleResolution(t, 16, 8, []styleCase{
		{name: "particles mono", modeID: "attract_particles", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "particles grayscale", modeID: "attract_particles", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "particles color", modeID: "attract_particles", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "plasma mono", modeID: "attract_plasma", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "plasma grayscale", modeID: "attract_plasma", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "plasma color", modeID: "attract_plasma", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "shapes mono", modeID: "attract_shapes", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "shapes grayscale", modeID: "attract_shapes", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "shapes color", modeID: "attract_shapes", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "starfield mono", modeID: "attract_starfield", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "starfield grayscale", modeID: "attract_starfield", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "starfield color", modeID: "attract_starfield", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "waveform mono", modeID: "attract_waveform", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "waveform grayscale", modeID: "attract_waveform", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "waveform color", modeID: "attract_waveform", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "matrix mono", modeID: "attract_matrix", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "matrix grayscale", modeID: "attract_matrix", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "matrix color", modeID: "attract_matrix", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
		{name: "geometric mono", modeID: "attract_geometric", capability: panelcap.MonoFast, wantStyle: "mono-fast-16x8"},
		{name: "geometric grayscale", modeID: "attract_geometric", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-16x8"},
		{name: "geometric color", modeID: "attract_geometric", capability: panelcap.ColorFast, wantStyle: "color-fast-16x8"},
	})
}

func TestAttractModes_8x16StyleResolution(t *testing.T) {
	runUltraLowResStyleResolution(t, 8, 16, []styleCase{
		{name: "particles mono", modeID: "attract_particles", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "particles grayscale", modeID: "attract_particles", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "particles color", modeID: "attract_particles", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "plasma mono", modeID: "attract_plasma", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "plasma grayscale", modeID: "attract_plasma", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "plasma color", modeID: "attract_plasma", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "shapes mono", modeID: "attract_shapes", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "shapes grayscale", modeID: "attract_shapes", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "shapes color", modeID: "attract_shapes", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "starfield mono", modeID: "attract_starfield", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "starfield grayscale", modeID: "attract_starfield", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "starfield color", modeID: "attract_starfield", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "waveform mono", modeID: "attract_waveform", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "waveform grayscale", modeID: "attract_waveform", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "waveform color", modeID: "attract_waveform", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "matrix mono", modeID: "attract_matrix", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "matrix grayscale", modeID: "attract_matrix", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "matrix color", modeID: "attract_matrix", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
		{name: "geometric mono", modeID: "attract_geometric", capability: panelcap.MonoFast, wantStyle: "mono-fast-8x16"},
		{name: "geometric grayscale", modeID: "attract_geometric", capability: panelcap.GrayscaleFast, wantStyle: "grayscale-fast-8x16"},
		{name: "geometric color", modeID: "attract_geometric", capability: panelcap.ColorFast, wantStyle: "color-fast-8x16"},
	})
}

func runUltraLowResStyleResolution(t *testing.T, w, h int, cases []styleCase) {
	t.Helper()
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			hints := textlayout.TextHints{PixelWidth: w, PixelHeight: h, Capability: tc.capability}
			clock := frameclock.NewManual(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
			inst, ok := displaymodes.GetInstance(tc.modeID, modeapi.Env{Hints: hints, Clock: clock})
			if !ok {
				t.Fatalf("GetInstance(%q) returned ok=false", tc.modeID)
			}

			got := inst.BuildView().StyleReport.Name
			if got != tc.wantStyle {
				t.Fatalf("%s resolved style %q, want %q", tc.modeID, got, tc.wantStyle)
			}
		})
	}
}
