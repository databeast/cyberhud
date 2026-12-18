package cyberhudd

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

// testFlags returns daemonFlags at the flag defaults Main declares.
func testFlags() daemonFlags {
	s := func(v string) *string { return &v }
	i := func(v int) *int { return &v }
	b := func(v bool) *bool { return &v }
	scan, ppi := 2*time.Second, 0.0
	return daemonFlags{
		socket: s("/run/cyberhudd/console.sock"), i2c: s("/dev/i2c-1"), scan: &scan,
		noDisplay: b(false), noInput: b(false), panel: s(""),
		width: i(-1), height: i(-1), xOffset: i(-1), yOffset: i(-1),
		madctl: s(""), rotate: s(""), ppi: &ppi,
		dc: s(""), rst: s(""), bl: s(""), busy: s(""),
		key1: s(""), key2: s(""), key3: s(""),
		up: s(""), down: s(""), left: s(""), right: s(""), press: s(""),
	}
}

func TestLoadConfigLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cyberhudd.json")
	data := `{"display": {"panel": "waveshare-1.3hat", "layout": {"main": [
		{"x": 0, "y": 0, "w": 240, "h": 120, "mode": "clock"},
		{"x": 0, "y": 120, "w": 240, "h": 120, "alias": "low", "modes": ["cpu", "load"]}
	]}}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	rc, err := resolveConfig(testFlags(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	layouts := rc.Display.Layout
	main := layouts["main"]
	if len(layouts) != 1 || len(main) != 2 {
		t.Fatalf("got %+v", layouts)
	}
	if main[0].W != 240 || main[0].H != 120 || main[0].Mode != "clock" {
		t.Errorf("entry 0 = %+v", main[0])
	}
	if main[1].Y != 120 || main[1].Alias != "low" || len(main[1].Modes) != 2 {
		t.Errorf("entry 1 = %+v", main[1])
	}
	if rc, _ := resolveConfig(testFlags(), nil, nil); rc.Display.Layout != nil {
		t.Error("no config file: want no layouts")
	}
}

// Unknown keys are reported with their path; free-form maps are not walked
// (Req 34.5).
func TestUnknownConfigKeys(t *testing.T) {
	data := []byte(`{"socket": "/s", "sokcet": 1, "display": {"panel": "x", "orientaton": "flip",
		"layout": {"main": []}}, "policies": {"anything": {"goes": 1}}}`)
	got := unknownConfigKeys(data)
	if want := []string{"display.orientaton", "sokcet"}; !slices.Equal(got, want) {
		t.Errorf("unknownConfigKeys = %v, want %v", got, want)
	}
}

// Every ResolvedConfig display setting reaches the dump (Req 34.2): a config
// with each one set, resolved and dumped, loads back to the same settings.
func TestDumpRoundTripsEverySetting(t *testing.T) {
	path := filepath.Join(t.TempDir(), "c.json")
	data := `{"socket": "/s", "i2c": "/dev/i2c-3", "scan": "5s", "display": {
		"disabled": true, "panel": "p", "disable_input": true, "ppi": 150,
		"orientation": {"main": "flip"}, "layout": {"main": [{"x": 0, "y": 0, "w": 10, "h": 10}]},
		"width": 10, "height": 20, "madctl": "0x20", "rotate": true, "x_offset": 1, "y_offset": 2,
		"dc": "GPIO1", "rst": "GPIO2", "bl": "GPIO3", "busy": "GPIO4",
		"input_key1": "a", "input_key2": "b", "input_key3": "c", "input_up": "d",
		"input_down": "e", "input_left": "f", "input_right": "g", "input_press": "h"}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := resolveConfig(testFlags(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Every display field is set, or the round trip proves nothing. The
	// all-screens Orientation and the per-screen form exclude each other in
	// the file; the per-screen one is set here.
	v := reflect.ValueOf(first.Display)
	for i := 0; i < v.NumField(); i++ {
		if v.Type().Field(i).Name == "Orientation" {
			continue
		}
		if v.Field(i).IsZero() {
			t.Fatalf("fixture leaves DisplayConfig.%s unset", v.Type().Field(i).Name)
		}
	}

	if err := os.WriteFile(path, []byte(first.Dump()), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	second, err := resolveConfig(testFlags(), nil, cfg)
	if err != nil {
		t.Fatal(err)
	}
	first.Policies, second.Policies = nil, nil
	if !reflect.DeepEqual(first, second) {
		t.Errorf("dump lost settings:\nfirst  %+v\nsecond %+v", first, second)
	}
}
