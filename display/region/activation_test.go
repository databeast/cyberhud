package region

import (
	"image"
	"reflect"
	"strings"
	"testing"
)

func TestResolveDefaultModePriority(t *testing.T) {
	avail := []string{"clock", "menu", "dashboard"}
	cases := []struct {
		name string
		cfg  PanelActivationConfig
		want string
		err  bool
	}{
		{"explicit default wins", PanelActivationConfig{DefaultMode: "clock", InputEnabled: true, AvailModes: avail}, "clock", false},
		{"explicit default must be available", PanelActivationConfig{DefaultMode: "ghost", InputEnabled: true, AvailModes: avail}, "menu", false},
		{"menu when input enabled", PanelActivationConfig{InputEnabled: true, AvailModes: avail}, "menu", false},
		{"menu ignored without input", PanelActivationConfig{AvailModes: avail}, "dashboard", false},
		{"menu needs to be available", PanelActivationConfig{InputEnabled: true, AvailModes: []string{"clock", "dashboard"}}, "dashboard", false},
		{"first available", PanelActivationConfig{AvailModes: []string{"wifi", "clock"}}, "wifi", false},
		{"none available", PanelActivationConfig{DefaultMode: "clock"}, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := resolveDefaultMode(c.cfg)
			if (err != nil) != c.err || got != c.want {
				t.Fatalf("got %q, %v; want %q (err=%v)", got, err, c.want, c.err)
			}
		})
	}
}

func TestResolveModesPrefersRegionOverrideAndReturnsACopy(t *testing.T) {
	cfg := PanelActivationConfig{
		AvailModes:  []string{"a", "b"},
		RegionModes: map[string][]string{"left": {"x"}, "empty": {}},
	}
	if got := resolveModes("left", cfg); !reflect.DeepEqual(got, []string{"x"}) {
		t.Errorf("override: %v", got)
	}
	for _, name := range []string{"right", "empty"} {
		got := resolveModes(name, cfg)
		if !reflect.DeepEqual(got, []string{"a", "b"}) {
			t.Errorf("%s: %v, want the available modes", name, got)
		}
		got[0] = "mutated"
		if cfg.AvailModes[0] != "a" {
			t.Errorf("%s: result aliases config.AvailModes", name)
		}
	}
	over := resolveModes("left", cfg)
	over[0] = "mutated"
	if cfg.RegionModes["left"][0] != "x" {
		t.Error("override result aliases config.RegionModes")
	}
}

func TestGenerateDefaultLayoutSingleScreenCoversWholeDisplay(t *testing.T) {
	cfg := PanelActivationConfig{
		Screens:    []ScreenPosition{declared(ScreenPosition{Name: "main", Controller: "st7735", Bounds: image.Rect(0, 0, 160, 80)})},
		AvailModes: []string{"clock", "dashboard"},
	}
	vd, _ := NewVirtualDisplayFromScreens(cfg.Screens)

	layout, err := GenerateDefaultLayout(vd, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Specs) != 1 {
		t.Fatalf("%d specs", len(layout.Specs))
	}
	s := layout.Specs[0]
	if s.Name != "default" || s.Controller != "st7735" || s.Bounds != vd.Bounds() || s.DefaultMode != "dashboard" {
		t.Fatalf("spec = %+v", s)
	}
	if !reflect.DeepEqual(s.Modes, []string{"clock", "dashboard"}) {
		t.Fatalf("modes = %v", s.Modes)
	}
}

func TestGenerateDefaultLayoutNoScreensIsAnError(t *testing.T) {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 10, 10))
	if _, err := GenerateDefaultLayout(vd, PanelActivationConfig{AvailModes: []string{"a"}}); err == nil {
		t.Fatal("expected an error")
	}
}

func multiScreenConfig() PanelActivationConfig {
	return PanelActivationConfig{
		Screens: []ScreenPosition{
			declared(ScreenPosition{Index: 1, Name: "right", Controller: "c2", Bounds: image.Rect(100, 0, 200, 50)}),
			declared(ScreenPosition{Index: 0, Name: "left", Controller: "c1", Bounds: image.Rect(0, 0, 100, 50)}),
		},
		AvailModes:  []string{"clock", "wifi"},
		ScreenModes: map[string]string{"left": "clock", "right": "wifi"},
	}
}

func TestGenerateDefaultLayoutMultiScreenOrdersByIndexAndUsesScreenBounds(t *testing.T) {
	cfg := multiScreenConfig()
	vd, _ := NewVirtualDisplayFromScreens(cfg.Screens)

	layout, err := GenerateDefaultLayout(vd, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Specs) != 2 || layout.Specs[0].Name != "left" || layout.Specs[1].Name != "right" {
		t.Fatalf("specs = %+v", layout.Specs)
	}
	if layout.Specs[1].Bounds != image.Rect(100, 0, 200, 50) || layout.Specs[1].DefaultMode != "wifi" || layout.Specs[1].Controller != "c2" {
		t.Fatalf("right spec = %+v", layout.Specs[1])
	}
	if cfg.Screens[0].Name != "right" {
		t.Error("GenerateDefaultLayout reordered the caller's screens")
	}
}

func TestGenerateDefaultLayoutMultiScreenRejectsUnavailableOrMissingModes(t *testing.T) {
	cfg := multiScreenConfig()
	cfg.ScreenModes["right"] = "ghost"
	vd, _ := NewVirtualDisplayFromScreens(cfg.Screens)
	if _, err := GenerateDefaultLayout(vd, cfg); err == nil || !strings.Contains(err.Error(), `"right"`) {
		t.Fatalf("unavailable mode: err = %v", err)
	}
	cfg.ScreenModes = nil
	cfg.DefaultMode = ""
	if _, err := GenerateDefaultLayout(vd, cfg); err == nil {
		t.Fatal("no screen modes and no default: expected an error")
	}
}

// PanelActivationConfig documents ScreenModes as per-screen overrides and says
// screens absent from the map "fall back to DefaultMode".
func TestGenerateDefaultLayoutMultiScreenFallsBackToDefaultMode(t *testing.T) {
	cfg := multiScreenConfig()
	cfg.ScreenModes = map[string]string{"left": "clock"}
	cfg.DefaultMode = "wifi"
	vd, _ := NewVirtualDisplayFromScreens(cfg.Screens)

	layout, err := GenerateDefaultLayout(vd, cfg)
	if err != nil {
		t.Fatalf("screen without an override should use DefaultMode: %v", err)
	}
	if layout.Specs[1].DefaultMode != "wifi" {
		t.Fatalf("right screen mode = %q, want the panel default wifi", layout.Specs[1].DefaultMode)
	}
}

func TestActivatePanelRequiresScreens(t *testing.T) {
	if _, err := ActivatePanel(PanelActivationConfig{AvailModes: []string{"a"}}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestActivatePanelWiresEverythingTogether(t *testing.T) {
	left, right := &fakeTarget{name: "left"}, &fakeTarget{name: "right"}
	cfg := multiScreenConfig()
	cfg.Screens[0].Target = right // index 1
	cfg.Screens[1].Target = left  // index 0
	cfg.PanelProduct = "  waveshare-test "
	cfg.PanelPPI = 150
	cfg.ConfigPPI = 120
	cfg.ModeValidator = func(m string) bool { return m != "banned" }

	act, err := ActivatePanel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if act.VirtualDisplay.Bounds() != image.Rect(0, 0, 200, 50) {
		t.Fatalf("vd bounds %v", act.VirtualDisplay.Bounds())
	}
	if n := len(act.RegionManager.Regions()); n != 2 {
		t.Fatalf("%d regions", n)
	}
	if act.RegionManager.modeValidator == nil || act.RegionManager.modeValidator("banned") {
		t.Error("ModeValidator was not installed on the manager")
	}
	if act.RegionManager.panelProduct != "waveshare-test" || act.RegionManager.panelPPI != 150 || act.RegionManager.configPPI != 120 {
		t.Errorf("panel identity not propagated: %q %v %v", act.RegionManager.panelProduct, act.RegionManager.panelPPI, act.RegionManager.configPPI)
	}
	l, _ := act.RegionManager.Region(0)
	if l.Name() != "left" || l.TextHints().PanelProduct != "waveshare-test" {
		t.Errorf("region 0 = %q hints.PanelProduct=%q", l.Name(), l.TextHints().PanelProduct)
	}
	if l.CurrentMode() != "clock" {
		t.Errorf("left default mode = %q", l.CurrentMode())
	}
	if act.FlushPath == nil || act.RenderLoop == nil {
		t.Fatal("activation is missing components")
	}

	// End to end: what a region draws appears on its own screen, at the
	// screen's own origin, and nowhere else.
	r, _ := act.RegionManager.RegionByName("right")
	r.Surface().DrawRect(image.Rect(0, 0, 1, 1), red)
	if err := act.FlushPath.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := pixel(right.last(t), 0, 0); got != red {
		t.Errorf("right screen (0,0) = %v, want red", got)
	}
	if got := pixel(left.last(t), 0, 0); got != black {
		t.Errorf("left screen (0,0) = %v, want black", got)
	}
}

func TestActivatePanelUsesExplicitLayoutOverDefault(t *testing.T) {
	cfg := PanelActivationConfig{
		Screens:    []ScreenPosition{declared(ScreenPosition{Name: "main", Bounds: image.Rect(0, 0, 100, 50)})},
		AvailModes: []string{"clock"},
		Layout: &RegionLayout{Specs: []RegionSpec{
			{Name: "top", Bounds: image.Rect(0, 0, 100, 25)},
			{Name: "bottom", Bounds: image.Rect(0, 25, 100, 50)},
		}},
	}
	act, err := ActivatePanel(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(act.RegionManager.Regions()); n != 2 {
		t.Fatalf("%d regions, want the explicit layout's 2", n)
	}
	if _, ok := act.RegionManager.RegionByName("default"); ok {
		t.Error("default region generated despite an explicit layout")
	}
}

func TestActivatePanelSurfacesLayoutFailures(t *testing.T) {
	bad := PanelActivationConfig{
		Screens:    []ScreenPosition{declared(ScreenPosition{Name: "main", Bounds: image.Rect(0, 0, 100, 50)})},
		AvailModes: []string{"clock"},
		Layout: &RegionLayout{Specs: []RegionSpec{
			{Name: "a", Bounds: image.Rect(0, 0, 60, 50)},
			{Name: "b", Bounds: image.Rect(50, 0, 100, 50)},
		}},
	}
	if _, err := ActivatePanel(bad); err == nil || !strings.Contains(err.Error(), "allocation") {
		t.Fatalf("overlapping layout: err = %v", err)
	}

	noModes := PanelActivationConfig{Screens: []ScreenPosition{declared(ScreenPosition{Name: "main", Bounds: image.Rect(0, 0, 10, 10)})}}
	if _, err := ActivatePanel(noModes); err == nil || !strings.Contains(err.Error(), "resolution") {
		t.Fatalf("no modes: err = %v", err)
	}

	badScreen := PanelActivationConfig{Screens: []ScreenPosition{declared(ScreenPosition{Name: "flat", Bounds: image.Rect(0, 0, 10, 0)})}, AvailModes: []string{"a"}}
	if _, err := ActivatePanel(badScreen); err == nil || !strings.Contains(err.Error(), "virtual display") {
		t.Fatalf("degenerate screen: err = %v", err)
	}
}
