package menu_test

import (
	"image"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu"
)

// layoutMenu is a menu on region "main" of a layout of peers, on the mode
// list, allowed only clock and the menu, so the clock is its first entry.
func layoutMenu(t *testing.T, peers []modeapi.RegionInfo) *powerMenu {
	t.Helper()
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	menu.SetPolicy(menu.DefaultPolicy())
	pm := &powerMenu{t: t, clock: frameclock.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))}
	pm.inst = menu.NewInstanceForTest(modeapi.Env{
		Region: "main",
		Hints:  textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240)),
		Clock:  pm.clock,
		Modes:  []string{"clock", "menu"},
		Peers:  func() []modeapi.RegionInfo { return peers },
	})
	pm.frame(0)
	return pm
}

var twoRegions = []modeapi.RegionInfo{
	{Name: "main", Mode: "menu"},
	{Name: "side", Mode: "clock"},
}

func TestOneRegionSwitchesAtOnce(t *testing.T) {
	pm := layoutMenu(t, twoRegions[:1])
	pm.press("select")
	if mode, ok := pm.inst.(modeapi.SwitchRequester).TakeSwitch(); !ok || mode != "clock" {
		t.Errorf("select with one region = %q, %v; want a switch to clock", mode, ok)
	}
}

func TestSeveralRegionsOfferTheRegionChoice(t *testing.T) {
	pm := layoutMenu(t, twoRegions)
	pm.press("select")
	rows := pm.frame(0)
	if len(rows) != 3 || rows[0] != "main (here)" || rows[1] != "side: Clock" || rows[2] != "Back" {
		t.Fatalf("region choice rows = %q, want main (here), side: Clock, Back", rows)
	}
	if _, ok := pm.inst.(modeapi.SwitchRequester).TakeSwitch(); ok {
		t.Fatal("choosing a mode switched before a region was chosen")
	}

	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	region, mode, ok := pm.inst.(modeapi.TargetedSwitchRequester).TakeTargetedSwitch()
	if !ok || region != "side" || mode != "clock" {
		t.Errorf("sending to side = %q %q %v, want side clock", region, mode, ok)
	}
	if rows := pm.frame(0); rows[0] != "Clock" {
		t.Errorf("after sending, rows = %q, want the mode list back", rows)
	}
}

func TestChoosingHereSwitchesThisRegion(t *testing.T) {
	pm := layoutMenu(t, twoRegions)
	pm.press("select")
	pm.frame(0)
	pm.press("select")
	if mode, ok := pm.inst.(modeapi.SwitchRequester).TakeSwitch(); !ok || mode != "clock" {
		t.Errorf("choosing here = %q, %v; want a switch to clock", mode, ok)
	}
}

func TestBackLeavesTheRegionChoice(t *testing.T) {
	pm := layoutMenu(t, twoRegions)
	pm.press("select")
	pm.frame(0)
	pm.press("next_row")
	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	if rows := pm.frame(0); rows[0] != "Clock" {
		t.Errorf("after Back, rows = %q, want the mode list", rows)
	}
	if _, _, ok := pm.inst.(modeapi.TargetedSwitchRequester).TakeTargetedSwitch(); ok {
		t.Error("Back sent the mode somewhere")
	}
}

func TestRegionsThatRefuseTheModeAreNotOffered(t *testing.T) {
	pm := layoutMenu(t, []modeapi.RegionInfo{
		{Name: "main", Mode: "menu"},
		{Name: "side", Mode: "ticker", Modes: []string{"ticker"}},
	})
	pm.press("select")
	if mode, ok := pm.inst.(modeapi.SwitchRequester).TakeSwitch(); !ok || mode != "clock" {
		t.Errorf("with no other region allowing clock = %q, %v; want a switch here", mode, ok)
	}
}
