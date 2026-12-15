package region

import (
	"image"
	"testing"
)

func TestResetLayoutRestoresStartingRegion(t *testing.T) {
	rm, _ := newReplaceManager(t)

	slices, err := SlicesFromPreset(PresetFourCross, image.Pt(480, 800))
	if err != nil {
		t.Fatal(err)
	}
	slices[0].Mode = "cpu"
	slices[0].Modes = []string{"cpu"}
	slices[2].Alias = "corner"
	if err := rm.ReplaceLayout("main", slices); err != nil {
		t.Fatal(err)
	}
	if len(rm.Layouts()) != 1 {
		t.Fatalf("split screen should report a layout, got %v", rm.Layouts())
	}

	if err := rm.ResetLayout("MAIN"); err != nil {
		t.Fatal(err)
	}
	regions := rm.Regions()
	if len(regions) != 1 {
		t.Fatalf("got %d regions after reset, want 1", len(regions))
	}
	r := regions[0]
	if r.Name() != "default" {
		t.Errorf("name = %q, want the starting name default", r.Name())
	}
	if r.Bounds() != image.Rect(0, 0, 480, 800) {
		t.Errorf("bounds = %v, want the whole screen", r.Bounds())
	}
	if got := r.CurrentMode(); got != "cpu" {
		t.Errorf("mode = %q, want cpu carried on from the first region", got)
	}
	if got := r.Modes(); len(got) != 2 || got[0] != "clock" || got[1] != "cpu" {
		t.Errorf("allowed modes = %v, want the starting list [clock cpu]", got)
	}
	if r.Alias() != "" {
		t.Errorf("alias = %q, want none", r.Alias())
	}
	if _, ok := rm.RegionByName("corner"); ok {
		t.Error("alias of a removed region still resolves")
	}
	if got := rm.Layouts(); len(got) != 0 {
		t.Errorf("reset screen must drop out of the saved layout, got %v", got)
	}
}

func TestResetLayoutUnknownScreen(t *testing.T) {
	rm, _ := newReplaceManager(t)
	if err := rm.ResetLayout("side"); err == nil {
		t.Fatal("want an error for an unknown screen")
	}
	if len(rm.Regions()) != 1 || rm.Regions()[0].Name() != "default" {
		t.Error("a failed reset must leave the regions alone")
	}
}

func TestResetLayoutQueuesWhileLoopOwnsRegions(t *testing.T) {
	rm, _ := newReplaceManager(t)
	slices, _ := SlicesFromPreset(PresetTwoVertical, image.Pt(480, 800))
	if err := rm.ReplaceLayout("main", slices); err != nil {
		t.Fatal(err)
	}
	rm.acquireForLoop()
	if err := rm.ResetLayout("main"); err != nil {
		t.Fatal(err)
	}
	if len(rm.Regions()) != 2 {
		t.Fatal("reset must wait for the render loop while it owns the regions")
	}
	if _, changed := rm.applyPendingLayouts(); !changed {
		t.Fatal("queued reset was not applied")
	}
	rm.releaseFromLoop()
	if regions := rm.Regions(); len(regions) != 1 || regions[0].Name() != "default" {
		t.Fatalf("got %d regions after the loop applied the reset", len(regions))
	}
}
