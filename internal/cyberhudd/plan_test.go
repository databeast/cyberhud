package cyberhudd

import (
	"image"
	"reflect"
	"slices"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	_ "github.com/databeast/cyberhud/display/modes/all"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

func getPanel(t *testing.T, name string) panels.Definition {
	t.Helper()
	p, err := panels.Get(name)
	if err != nil {
		t.Fatalf("panels.Get(%q): %v", name, err)
	}
	return p
}

func TestPlanRegionsSingleDefaultModeWithInput(t *testing.T) {
	p := getPanel(t, "waveshare-2.2")
	p.Screens[0].Policy.Default = ""
	p.Screens[0].Policy.Excluded = nil
	p.Screens[0].Policy.InputEnabled = true
	displays := PlanRegions(p, p.Primary().Policy.InputEnabled, nil)
	if len(displays) != 1 {
		t.Fatalf("PlanRegions len=%d, want 1", len(displays))
	}
	if displays[0].Default != "menu" {
		t.Fatalf("Default=%q, want menu", displays[0].Default)
	}
	if !slices.Contains(displays[0].Modes, "menu") {
		t.Fatalf("mode list %v does not include menu", displays[0].Modes)
	}
}

func TestPlanRegionsVirtualDefaults(t *testing.T) {
	p := getPanel(t, "waveshare-triple-screen")
	for i := range p.Screens {
		p.Screens[i].Policy.Excluded = nil
		p.Screens[i].Policy.Default = ""
		p.Screens[i].Policy.InputEnabled = false
	}
	displays := PlanRegions(p, p.Primary().Policy.InputEnabled, nil)
	if len(displays) != 3 {
		t.Fatalf("PlanRegions len=%d, want 3", len(displays))
	}
	for i, d := range displays {
		if d.Default != "dashboard" {
			t.Fatalf("displays[%d].Default=%q, want dashboard", i, d.Default)
		}
		if len(d.Modes) == 0 {
			t.Fatalf("displays[%d].Modes is empty", i)
		}
	}
}

func TestPlanRegionsExcludedModes(t *testing.T) {
	p := getPanel(t, "waveshare-2.2")
	p.Screens[0].Policy.Excluded = []string{"menu", "ticker"}
	p.Screens[0].Policy.InputEnabled = true
	displays := PlanRegions(p, p.Primary().Policy.InputEnabled, nil)
	if len(displays) != 1 {
		t.Fatalf("PlanRegions len=%d, want 1", len(displays))
	}
	if slices.Contains(displays[0].Modes, "menu") || slices.Contains(displays[0].Modes, "ticker") {
		t.Fatalf("excluded modes leaked into mode list: %v", displays[0].Modes)
	}
	if displays[0].Default == "menu" {
		t.Fatalf("default should fall back when menu is excluded, got %q", displays[0].Default)
	}
}

func TestPlanRegionsSlowPanelIncludesClock(t *testing.T) {
	p := getPanel(t, "adafruit-2.13-ssd1680")
	p.Screens[0].Policy.InputEnabled = true
	displays := PlanRegions(p, p.Primary().Policy.InputEnabled, nil)
	if len(displays) != 1 || !slices.Contains(displays[0].Modes, "clock") {
		t.Fatalf("PlanRegions = %+v, want one display that includes clock", displays)
	}
}

// The boot policy's mode goes first and becomes the default on the screen it
// names, and only there (Req 27.1 to 27.3).
func TestPlanRegionsBootModeFirstOnPrimaryOnly(t *testing.T) {
	p := getPanel(t, "waveshare-triple-screen")
	plan := PlanRegions(p, false, catalog.SystemdBootPolicy{})
	if len(plan) != 3 {
		t.Fatalf("plan has %d screens, want 3", len(plan))
	}
	for _, s := range plan {
		hasBoot := len(s.Modes) > 0 && s.Modes[0] == "systemd"
		if s.Index == 0 {
			if !hasBoot || s.Default != "systemd" {
				t.Errorf("screen 0: modes %v default %q, want systemd first and default", s.Modes, s.Default)
			}
			if n := countOf(s.Modes, "systemd"); n != 1 {
				t.Errorf("screen 0 lists systemd %d times", n)
			}
			continue
		}
		if s.Default == "systemd" {
			t.Errorf("screen %d defaults to systemd", s.Index)
		}
	}
}

func countOf(list []string, s string) int {
	n := 0
	for _, v := range list {
		if v == s {
			n++
		}
	}
	return n
}

// A panel's preset layout slices every screen the config leaves alone.
func TestPanelLayouts(t *testing.T) {
	screens := []region.ScreenInfo{{Name: "left", Size: image.Pt(100, 50)}, {Name: "right", Size: image.Pt(100, 50)}}
	configured := map[string][]region.SliceConfig{"LEFT": {{X: 0, Y: 0, W: 100, H: 50}}}

	got, err := panelLayouts(panels.Definition{}, configured, screens)
	if err != nil || len(got) != 1 {
		t.Fatalf("no preset: got %v, %v; want the configured layouts", got, err)
	}

	got, err = panelLayouts(panels.Definition{LayoutName: "2-horizontal"}, configured, screens)
	if err != nil {
		t.Fatal(err)
	}
	if len(got["LEFT"]) != 1 {
		t.Errorf("configured screen = %v, want the config's one slice", got["LEFT"])
	}
	if want := []region.SliceConfig{{X: 0, Y: 0, W: 50, H: 50}, {X: 50, Y: 0, W: 50, H: 50}}; !reflect.DeepEqual(got["right"], want) {
		t.Errorf("unconfigured screen = %v, want %v", got["right"], want)
	}

	if _, err := panelLayouts(panels.Definition{LayoutName: "5-spiral"}, configured, screens); err == nil {
		t.Error("an unknown preset was accepted")
	}
}

// A panel with no excluded modes may show every registered mode.
func TestPlanRegionsNoExclusionsListsEveryMode(t *testing.T) {
	p := getPanel(t, "waveshare-1.44")
	if len(p.Primary().Policy.Excluded) != 0 {
		t.Fatalf("ExcludedModes = %v, want none", p.Primary().Policy.Excluded)
	}
	p.Screens[0].Policy.InputEnabled = true
	displays := PlanRegions(p, p.Primary().Policy.InputEnabled, nil)
	if len(displays) != 1 {
		t.Fatalf("PlanRegions len=%d, want 1", len(displays))
	}
	if want := allModes(); len(want) == 0 || !slices.Equal(displays[0].Modes, want) {
		t.Errorf("Modes = %v, want every registered mode %v", displays[0].Modes, want)
	}
}
