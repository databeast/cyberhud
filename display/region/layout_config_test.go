package region

import (
	"image"
	"reflect"
	"testing"
)

func TestLayoutsEmptyUntilSliced(t *testing.T) {
	rm, _ := newReplaceManager(t)
	if got := rm.Layouts(); len(got) != 0 {
		t.Errorf("unsliced panel: Layouts() = %v, want empty", got)
	}
}

func TestApplyLayoutsAndLayoutsRoundTrip(t *testing.T) {
	rm, _ := newReplaceManager(t)
	in := map[string][]SliceConfig{
		"main": {
			{X: 0, Y: 0, W: 480, H: 400},
			{X: 0, Y: 400, W: 240, H: 400, Alias: "left", Mode: "cpu"},
			{X: 240, Y: 400, W: 240, H: 400, Alias: "right", Modes: []string{"cpu"}},
		},
	}
	if errs := rm.ApplyLayouts(in); len(errs) != 0 {
		t.Fatalf("ApplyLayouts errors: %v", errs)
	}

	regions := rm.Regions()
	if len(regions) != 3 {
		t.Fatalf("got %d regions, want 3", len(regions))
	}
	if got := regions[0].CurrentMode(); got != "clock" {
		t.Errorf("main.0 mode = %q, want the inherited clock", got)
	}
	if got := regions[1].CurrentMode(); got != "cpu" {
		t.Errorf("main.1 mode = %q, want cpu", got)
	}
	if got := regions[2].CurrentMode(); got != "" {
		t.Errorf("main.2 mode = %q, want blank", got)
	}

	want := map[string][]SliceConfig{
		"main": {
			{X: 0, Y: 0, W: 480, H: 400, Mode: "clock"},
			{X: 0, Y: 400, W: 240, H: 400, Alias: "left", Mode: "cpu"},
			{X: 240, Y: 400, W: 240, H: 400, Alias: "right", Modes: []string{"cpu"}},
		},
	}
	if got := rm.Layouts(); !reflect.DeepEqual(got, want) {
		t.Errorf("Layouts() =\n  %+v\nwant\n  %+v", got, want)
	}
}

func TestApplyLayoutsReportsBadScreenAndKeepsIt(t *testing.T) {
	rm, _ := newReplaceManager(t)
	errs := rm.ApplyLayouts(map[string][]SliceConfig{
		"main":    {{X: 0, Y: 0, W: 500, H: 800}},
		"nowhere": {{X: 0, Y: 0, W: 10, H: 10}},
	})
	if len(errs) != 2 || errs["main"] == nil || errs["nowhere"] == nil {
		t.Fatalf("want an error for both screens, got %v", errs)
	}
	regions := rm.Regions()
	if len(regions) != 1 || regions[0].Name() != "default" {
		t.Errorf("screen changed after an invalid layout: %d regions", len(regions))
	}
}

func TestSliceConfigRejectsModeOutsideItsModes(t *testing.T) {
	rm, _ := newReplaceManager(t)
	err := rm.ReplaceLayout("main", []Slice{{Bounds: image.Rect(0, 0, 10, 10), Mode: "clock", Modes: []string{"cpu"}}})
	if err == nil {
		t.Error("want an error for a mode not in the region's modes")
	}
}
