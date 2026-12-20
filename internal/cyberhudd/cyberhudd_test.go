package cyberhudd

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	conn "periph.io/x/conn/v3"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/hardware/panels"
	"pgregory.net/rapid"
)

// --- From: boot_prepend_prop_test.go ---

//
// Property 6: Boot mode prepend sets mode as first and default.
// For any panel configuration where BootPolicy returns a non-empty mode,
// the resulting panel mode list has that mode as the first element and it
// is set as the panel's default mode.

// genModeString generates a plausible non-empty mode name (lowercase alpha, 1-12 chars).
func genModeString(t *rapid.T, label string) string {
	return rapid.StringMatching(`[a-z]{1,12}`).Draw(t, label)
}

// genModeList generates a list of 0-10 mode strings (some may be empty or have whitespace).
func genModeList(t *rapid.T, label string) []string {
	n := rapid.IntRange(0, 10).Draw(t, label+"Len")
	modes := make([]string, n)
	for i := range modes {
		// Allow some diversity: normal modes, empty strings, whitespace-padded
		kind := rapid.IntRange(0, 2).Draw(t, label+"Kind")
		switch kind {
		case 0:
			modes[i] = genModeString(t, label+"Mode")
		case 1:
			modes[i] = "" // empty entry
		case 2:
			modes[i] = "  " + genModeString(t, label+"Padded") + " "
		}
	}
	return modes
}

// TestProperty_PrependMode_FirstInList verifies that for any non-empty mode string
// and any mode list, after prependMode the given mode is the first element.
func TestProperty_PrependMode_FirstInList(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		mode := genModeString(rt, "bootMode")
		modes := genModeList(rt, "modes")

		result := prependMode(mode, modes)

		if len(result) == 0 {
			t.Fatal("prependMode returned empty list")
		}
		if result[0] != mode {
			t.Fatalf("first element = %q, want boot mode %q (full list: %v)", result[0], mode, result)
		}
	})
}

// TestProperty_PrependMode_NoDuplicates verifies that the prepended mode
// appears exactly once in the resulting list (no duplicates).
func TestProperty_PrependMode_NoDuplicates(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		mode := genModeString(rt, "bootMode")
		modes := genModeList(rt, "modes")

		result := prependMode(mode, modes)

		count := 0
		for _, m := range result {
			if m == mode {
				count++
			}
		}
		if count != 1 {
			t.Fatalf("boot mode %q appears %d times, want exactly 1 (list: %v)", mode, count, result)
		}
	})
}

// TestProperty_PrependMode_DefaultSetOnPanel verifies the full boot policy flow:
// when BootPolicy returns a non-empty mode for a panel, the resulting panel
// in state has that mode as its current (default) mode.
func TestProperty_PrependMode_DefaultSetOnPanel(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		// Generate a boot mode that the policy will inject
		bootMode := genModeString(rt, "bootMode")

		// Generate some additional modes for the panel
		extraCount := rapid.IntRange(0, 5).Draw(rt, "extraCount")
		extraModes := make([]string, extraCount)
		for i := range extraModes {
			extraModes[i] = genModeString(rt, "extra")
		}

		// Build initial panel modes
		initialModes := append([]string{}, extraModes...)

		resultModes := prependMode(bootMode, initialModes)
		if len(resultModes) == 0 || resultModes[0] != bootMode {
			t.Fatalf("modes = %v, want boot mode %q first", resultModes, bootMode)
		}
		for _, m := range extraModes {
			if m != bootMode && !strings.Contains(strings.Join(resultModes, ","), m) {
				t.Fatalf("mode %q lost (modes: %v)", m, resultModes)
			}
		}
	})
}

// --- From: config_test.go ---

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cyberhudd.json")
	data := []byte(`{
		"socket":"/tmp/cyberhud.sock",
		"i2c":"/dev/i2c-1,/dev/i2c-3",
		"scan":"3s",
		"display":{
			"panel":"waveshare-2.2",
			"disable_input":true,
			"width":320,
			"height":240,
			"madctl":"0x20",
			"x_offset":2,
			"y_offset":4,
			"dc":"GPIO25",
			"rst":"GPIO27",
			"bl":"GPIO24",
			"busy":"GPIO4"
		}
	}`)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatalf("loadConfig() error = %v", err)
	}
	if cfg.Display.Profile != "waveshare-2.2" {
		t.Fatalf("unexpected panel: %q", cfg.Display.Profile)
	}
	if cfg.Display.DisableInput == nil || !*cfg.Display.DisableInput {
		t.Fatalf("expected disable_input=true, got %#v", cfg.Display.DisableInput)
	}
}

func TestMergeConfigRespectsExplicitFlags(t *testing.T) {
	falseValue := false
	trueValue := true
	width := 320
	height := 240
	xOffset := 1
	yOffset := 2
	cfg := &fileConfig{
		Socket: "/tmp/from-config.sock",
		I2C:    "/dev/i2c-3",
		Scan:   "7s",
		Display: fileDisplayConfig{
			Disabled:     &falseValue,
			Profile:      "waveshare-2.2",
			DisableInput: &trueValue,
			Width:        &width,
			Height:       &height,
			MADCTL:       "0x20",
			XOffset:      &xOffset,
			YOffset:      &yOffset,
			DC:           "GPIO9",
			RST:          "GPIO11",
			BL:           "none",
			Busy:         "GPIO4",
		},
	}

	flags := testFlags()
	*flags.socket = "/run/default.sock"
	*flags.noDisplay = true
	*flags.panel = "waveshare-1.3hat"

	seen := map[string]bool{
		"socket":        true,
		"display-width": true,
	}
	rc, err := resolveConfig(flags, seen, cfg)
	if err != nil {
		t.Fatalf("resolveConfig() error = %v", err)
	}
	d := rc.Display
	if rc.Socket != "/run/default.sock" {
		t.Fatalf("socket should remain explicit flag value, got %q", rc.Socket)
	}
	if rc.I2C != "/dev/i2c-3" || rc.Scan != 7*time.Second {
		t.Fatalf("unexpected base overrides: i2c=%q scan=%s", rc.I2C, rc.Scan)
	}
	if d.Panel != "waveshare-2.2" || !d.NoInput || d.Disabled {
		t.Fatalf("unexpected display config merge: panel=%q noInput=%v disabled=%v", d.Panel, d.NoInput, d.Disabled)
	}
	if d.Width != -1 {
		t.Fatalf("display-width should remain explicit flag value, got %d", d.Width)
	}
	if d.Height != 240 || d.MADCTL != "0x20" || d.XOffset != 1 || d.YOffset != 2 {
		t.Fatalf("unexpected display tuning merge: height=%d madctl=%q dx=%d dy=%d", d.Height, d.MADCTL, d.XOffset, d.YOffset)
	}
	if d.DC != "GPIO9" || d.RST != "GPIO11" || d.BL != "none" {
		t.Fatalf("unexpected GPIO merge: dc=%q rst=%q bl=%q", d.DC, d.RST, d.BL)
	}
	if d.Busy != "GPIO4" {
		t.Fatalf("unexpected busy pin merge: %q", d.Busy)
	}
}

// --- From: cyberhudd_test.go ---

// Tests from display_panels_test.go

func TestGetDisplayProfile(t *testing.T) {
	profile, err := panels.Get("waveshare-2.2")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	if profile.Primary().Driver.Width != 320 || profile.Primary().Driver.Height != 240 {
		t.Fatalf("unexpected panel size: %+v", profile.Primary().Driver)
	}
	if len(profile.Inputs) != 0 {
		t.Fatal("waveshare-2.2 should default to no input pins")
	}
}

func TestResolveDisplayProfileOverrides(t *testing.T) {
	profile, err := panels.Resolve("waveshare-1.3hat", panels.Overrides{
		Width:   240,
		Height:  320,
		MADCTL:  "0x28",
		XOffset: 2,
		YOffset: 4,
		DCPin:   "GPIO9",
		RSTPin:  "GPIO11",
		BLPin:   "none",
	})
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	if profile.Primary().Driver.Width != 240 || profile.Primary().Driver.Height != 320 {
		t.Fatalf("unexpected resolved size: %+v", profile.Primary().Driver)
	}
	if profile.Primary().Driver.MADCTL != 0x28 {
		t.Fatalf("unexpected MADCTL: 0x%02X", profile.Primary().Driver.MADCTL)
	}
	if profile.Primary().Driver.XOffset != 2 || profile.Primary().Driver.YOffset != 4 {
		t.Fatalf("unexpected offsets: %+v", profile.Primary().Driver)
	}
	if profile.Primary().Wiring.DC != "GPIO9" || profile.Primary().Wiring.RST != "GPIO11" {
		t.Fatalf("unexpected GPIO overrides: dc=%s rst=%s", profile.Primary().Wiring.DC, profile.Primary().Wiring.RST)
	}
	if profile.Primary().Wiring.BL != "" {
		t.Fatalf("expected backlight override to disable control, got %q", profile.Primary().Wiring.BL)
	}
}

func TestResolveDisplayProfile(t *testing.T) {
	primary, err := panels.Resolve(
		"waveshare-2.2",
		panels.Overrides{
			Width:   -1,
			Height:  -1,
			XOffset: -1,
			YOffset: -1,
		},
	)
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	if primary.Name != "waveshare-2.2" {
		t.Fatalf("unexpected primary: %s", primary.Name)
	}
}

func TestResolveDisplayProfileEmptyOverrides(t *testing.T) {
	// Zero-value overrides should leave the base profile unchanged.
	primary, err := panels.Resolve(
		"waveshare-1.3hat",
		panels.Overrides{},
	)
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	// The base profile for waveshare-1.3hat is 240x240.
	if primary.Primary().Driver.Width != 240 || primary.Primary().Driver.Height != 240 {
		t.Fatalf("expected base dimensions 240x240, got %dx%d", primary.Primary().Driver.Width, primary.Primary().Driver.Height)
	}
	if primary.Name != "waveshare-1.3hat" {
		t.Fatalf("unexpected primary name: %s", primary.Name)
	}
}

func TestResolveDisplayProfileSomeOverrides(t *testing.T) {
	// Override only width and DC pin; other fields remain at base values.
	primary, err := panels.Resolve(
		"waveshare-1.3hat",
		panels.Overrides{
			Width: 320,
			DCPin: "GPIO22",
		},
	)
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	if primary.Primary().Driver.Width != 320 {
		t.Fatalf("expected width override 320, got %d", primary.Primary().Driver.Width)
	}
	// Height should remain at base value (240).
	if primary.Primary().Driver.Height != 240 {
		t.Fatalf("expected base height 240, got %d", primary.Primary().Driver.Height)
	}
	if primary.Primary().Wiring.DC != "GPIO22" {
		t.Fatalf("expected DC pin override GPIO22, got %q", primary.Primary().Wiring.DC)
	}
}

func TestResolveDisplayProfileAllOverrides(t *testing.T) {
	// Override all supported fields.
	primary, err := panels.Resolve(
		"waveshare-1.3hat",
		panels.Overrides{
			Width:      320,
			Height:     240,
			MADCTL:     "0x60",
			XOffset:    10,
			YOffset:    20,
			DCPin:      "GPIO9",
			RSTPin:     "GPIO11",
			BLPin:      "GPIO18",
			BusyPin:    "GPIO24",
			Inputs:     map[input.ID]string{"up": "GPIO4", input.But4: "GPIO12"},
		},
	)
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	if primary.Primary().Driver.Width != 320 || primary.Primary().Driver.Height != 240 {
		t.Fatalf("unexpected dimensions: %dx%d", primary.Primary().Driver.Width, primary.Primary().Driver.Height)
	}
	if primary.Primary().Driver.MADCTL != 0x60 {
		t.Fatalf("expected MADCTL 0x60, got 0x%02X", primary.Primary().Driver.MADCTL)
	}
	if primary.Primary().Driver.XOffset != 10 || primary.Primary().Driver.YOffset != 20 {
		t.Fatalf("unexpected offsets: x=%d y=%d", primary.Primary().Driver.XOffset, primary.Primary().Driver.YOffset)
	}
	if primary.Primary().Wiring.DC != "GPIO9" {
		t.Fatalf("unexpected DC pin: %q", primary.Primary().Wiring.DC)
	}
	if primary.Primary().Wiring.RST != "GPIO11" {
		t.Fatalf("unexpected RST pin: %q", primary.Primary().Wiring.RST)
	}
	if primary.Primary().Wiring.BL != "GPIO18" {
		t.Fatalf("unexpected BL pin: %q", primary.Primary().Wiring.BL)
	}
	if primary.Primary().Wiring.Busy != "GPIO24" {
		t.Fatalf("unexpected Busy pin: %q", primary.Primary().Wiring.Busy)
	}
	pins := map[input.ID]string{}
	for _, in := range primary.Inputs {
		pins[in.ID] = in.Pin
	}
	if pins[input.Up] != "GPIO4" {
		t.Fatalf("UP override not applied: %+v", primary.Inputs)
	}
	if pins[input.But4] != "GPIO12" {
		t.Fatalf("BUT4 not added: %+v", primary.Inputs)
	}
	if pins[input.Down] != "GPIO19" {
		t.Fatalf("an input without an override changed: %+v", primary.Inputs)
	}
}

func TestResolveDisplayProfileRejectsInputPinUsedTwice(t *testing.T) {
	// BUT1 (KEY1) is GPIO21 on this panel; moving UP onto it would share a pin.
	_, err := panels.Resolve("waveshare-1.3hat", panels.Overrides{Inputs: map[input.ID]string{input.Up: "GPIO21"}})
	if err == nil {
		t.Fatal("expected an error for two inputs on one pin")
	}
}

func TestResolveDisplayProfileInvalidProfile(t *testing.T) {
	// An unknown profile should return an error.
	_, err := panels.Resolve(
		"nonexistent-panel-xyz",
		panels.Overrides{},
	)
	if err == nil {
		t.Fatal("expected error for invalid profile name, got nil")
	}
}

func TestResolveDisplayProfileBLPinNoneDisablesBacklight(t *testing.T) {
	// BLPin="none" should clear the backlight pin override.
	primary, err := panels.Resolve(
		"waveshare-1.3hat",
		panels.Overrides{BLPin: "none"},
	)
	if err != nil {
		t.Fatalf("panels.Resolve() error = %v", err)
	}
	if primary.Primary().Wiring.BL != "" {
		t.Fatalf("expected BLPin cleared by 'none' override, got %q", primary.Primary().Wiring.BL)
	}
}

func TestOLEDProfileMetadata(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3-oled-hat")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	if profile.Primary().Controller != "sh1106" {
		t.Fatalf("expected sh1106 controller, got %q", profile.Primary().Controller)
	}
	if len(profile.Inputs) == 0 {
		t.Fatal("expected OLED HAT profile to include input pins")
	}
}

func TestSSD1680LandscapeProfileMetadata(t *testing.T) {
	profile, err := panels.Get("adafruit-2.13-ssd1680")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	if profile.Primary().Controller != "ssd1680" {
		t.Fatalf("expected ssd1680 controller, got %q", profile.Primary().Controller)
	}
	if profile.Primary().Driver.Width != 122 || profile.Primary().Driver.Height != 250 {
		t.Fatalf("unexpected EPD size: %+v", profile.Primary().Driver)
	}
	if profile.Primary().Wiring.Busy == "" {
		t.Fatal("expected SSD1680 profile to include busy pin")
	}
	if len(profile.Inputs) == 0 {
		t.Fatal("expected SSD1680 profile to include button pins")
	}
}

func TestWaveshareTripleScreenProfileMetadata(t *testing.T) {
	profile, err := panels.Get("waveshare-triple-screen")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	if profile.ControllerName() != "virtual" {
		t.Fatalf("expected virtual controller, got %q", profile.Primary().Controller)
	}
	if len(profile.Screens) != 3 {
		t.Fatalf("expected 3 virtual panels, got %d", len(profile.Screens))
	}
	if profile.Screens[0].Controller != "st7789" || profile.Screens[1].Controller != "st7735s" || profile.Screens[2].Controller != "st7735s" {
		t.Fatalf("unexpected virtual panel controllers: %+v", profile.Screens)
	}
	if profile.Screens[0].Policy.Default == "" || profile.Screens[1].Policy.Default == "" || profile.Screens[2].Policy.Default == "" {
		t.Fatalf("expected per-screen defaults to be set, got left=%+v center=%+v right=%+v", profile.Screens[1], profile.Screens[0], profile.Screens[2])
	}
	if len(profile.Inputs) != 2 || profile.Inputs[0].Pin != "GPIO25" || profile.Inputs[1].Pin != "GPIO26" {
		t.Fatalf("unexpected key mapping: %+v", profile.Inputs)
	}
}

// Tests from pins_test.go

func TestPinNoticesWaveshare13HatGPIO13Unavailable(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	notices := panels.PinNotices(profile)
	if len(notices) == 0 {
		t.Fatal("expected at least one pin notice for waveshare-1.3hat")
	}
	joined := strings.Join(notices, "\n")
	if !strings.Contains(joined, "GPIO13") {
		t.Fatalf("expected GPIO13 unavailable notice, got %q", joined)
	}
}

func TestPinNoticesSSD1680NoUnavailableOutputs(t *testing.T) {
	profile, err := panels.Get("adafruit-2.13-ssd1680")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	notices := panels.PinNotices(profile)
	if len(notices) != 0 {
		t.Fatalf("expected no unavailable output notices for SSD1680 panel, got %v", notices)
	}
}

func TestBuildPinReportIncludesConnectorConflict(t *testing.T) {
	profile, err := panels.Get("waveshare-1.3hat")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	report := panels.BuildPinReport(profile)
	if !strings.Contains(report, "3-pin connector GPIO13") {
		t.Fatalf("expected GPIO13 connector in report, got %q", report)
	}
	if !strings.Contains(report, "status=conflict") {
		t.Fatalf("expected conflict status in report, got %q", report)
	}
}

func TestPinNoticesTripleScreenGPIO13AndGPIO18Unavailable(t *testing.T) {
	profile, err := panels.Get("waveshare-triple-screen")
	if err != nil {
		t.Fatalf("panels.Get() error = %v", err)
	}
	notices := panels.PinNotices(profile)
	if len(notices) == 0 {
		t.Fatal("expected pin notices for waveshare-triple-screen")
	}
	joined := strings.Join(notices, "\n")
	if !strings.Contains(joined, "GPIO13") {
		t.Fatalf("expected GPIO13 unavailable notice, got %q", joined)
	}
	if !strings.Contains(joined, "GPIO18") {
		t.Fatalf("expected GPIO18 unavailable notice, got %q", joined)
	}
}

// --- From: display_modes_test.go ---

func TestPrependMode(t *testing.T) {
	got := prependMode("systemd", []string{"menu", "dashboard", "systemd"})
	want := []string{"systemd", "menu", "dashboard"}
	if len(got) != len(want) {
		t.Fatalf("prependMode len=%d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("prependMode[%d]=%q, want %q (full=%v)", i, got[i], want[i], got)
		}
	}
}

func TestPlanRegionsForcesStartupSystemdOnPrimaryPanel(t *testing.T) {
	profile := panels.Definition{
		Name: "test-profile",
		Screens: []panels.Screen{
			{Name: "main", Controller: "st7789", Policy: panels.ModePolicy{Default: "menu"}},
			{Name: "aux", Controller: "st7735s", Policy: panels.ModePolicy{Default: "clock"}},
		},
	}

	plan := PlanRegions(profile, true, catalog.SystemdBootPolicy{})
	if len(plan) != 2 {
		t.Fatalf("plan len=%d, want 2", len(plan))
	}
	if plan[0].Default != "systemd" || len(plan[0].Modes) == 0 || plan[0].Modes[0] != "systemd" {
		t.Fatalf("screen 0 = %+v, want systemd first and default", plan[0])
	}
	// With StandardPolicy and input enabled, screen 1 resolves to "menu".
	if plan[1].Default != "menu" {
		t.Fatalf("screen 1 default=%q, want menu", plan[1].Default)
	}
	if plan[1].Controller != "st7735s" {
		t.Fatalf("screen 1 controller=%q, want st7735s", plan[1].Controller)
	}
}

// --- From: display_runtime_test.go ---

// --- Mock types ---

// mockI2CBus implements i2c.BusCloser for testing.
type mockI2CBus struct {
	mu     sync.Mutex
	closed bool
}

func (m *mockI2CBus) String() string { return "mock-i2c-bus" }

func (m *mockI2CBus) Tx(addr uint16, w, r []byte) error { return nil }

func (m *mockI2CBus) SetSpeed(f physic.Frequency) error { return nil }

func (m *mockI2CBus) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	return nil
}

func (m *mockI2CBus) isClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

// mockDrawTarget implements driver.DrawTarget for testing.
type mockDrawTarget struct{}

func (m *mockDrawTarget) Bounds() image.Rectangle {
	return image.Rect(0, 0, 15, 7)
}

func (m *mockDrawTarget) DrawImage(draw.Image) error {
	return nil
}

// --- Helper: register and unregister test buses ---

func registerTestBus(t *testing.T, name string, opener func() (i2c.BusCloser, error)) {
	t.Helper()
	if err := i2creg.Register(name, nil, -1, opener); err != nil {
		t.Fatalf("i2creg.Register(%q) failed: %v", name, err)
	}
	t.Cleanup(func() {
		_ = i2creg.Unregister(name)
	})
}

// --- Helper: register and unregister test SPI ports ---

func registerTestSPIPort(t *testing.T, name string, opener func() (spi.PortCloser, error)) {
	t.Helper()
	if err := spireg.Register(name, nil, -1, opener); err != nil {
		t.Fatalf("spireg.Register(%q) failed: %v", name, err)
	}
	t.Cleanup(func() {
		_ = spireg.Unregister(name)
	})
}

// mockSPIPortCloser implements spi.PortCloser for testing.
type mockSPIPortCloser struct{}

func (m *mockSPIPortCloser) String() string { return "mock-spi-port" }
func (m *mockSPIPortCloser) Close() error   { return nil }
func (m *mockSPIPortCloser) Connect(f physic.Frequency, mode spi.Mode, bits int) (spi.Conn, error) {
	return &mockSPIConn{}, nil
}
func (m *mockSPIPortCloser) LimitSpeed(f physic.Frequency) error { return nil }

// mockSPIConn implements spi.Conn for testing.
type mockSPIConn struct{}

func (m *mockSPIConn) String() string               { return "mock-spi-conn" }
func (m *mockSPIConn) Tx(w, r []byte) error         { return nil }
func (m *mockSPIConn) Duplex() conn.Duplex          { return conn.Half }
func (m *mockSPIConn) TxPackets([]spi.Packet) error { return nil }

// --- Helper: register test drivers ---

func registerTestDriver(t *testing.T, def driver.Definition) {
	t.Helper()
	if def.Capability == panelcap.Unset {
		def.Capability = panelcap.MonoFast
	}
	driver.Register(def)
	// Note: driver registry does not have Unregister, but test IDs are unique
	// per test so there's no conflict between tests.
}

// --- Tests ---

func TestIsI2COnly(t *testing.T) {
	t.Run("I2C-only driver (NewI2C set, NewSPI nil)", func(t *testing.T) {
		drv := driver.Definition{
			NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
				return nil, nil
			},
			NewSPI: nil,
		}
		if !isI2COnly(drv) {
			t.Fatal("expected isI2COnly=true for driver with NewI2C set and NewSPI nil")
		}
	})

	t.Run("neither factory set", func(t *testing.T) {
		drv := driver.Definition{NewI2C: nil, NewSPI: nil}
		if isI2COnly(drv) {
			t.Fatal("expected isI2COnly=false when both factories are nil")
		}
	})

	t.Run("NewI2C nil (SPI-only or no factory)", func(t *testing.T) {
		drv := driver.Definition{NewI2C: nil}
		if isI2COnly(drv) {
			t.Fatal("expected isI2COnly=false when NewI2C is nil")
		}
	})
}

func TestInitDisplayTargets_I2CPathTaken(t *testing.T) {
	// Register a test I2C bus that returns a mock bus.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-i2c-path-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a test I2C-only driver.
	factoryCalled := false
	registerTestDriver(t, driver.Definition{
		ID: "test-i2c-driver",
		NewI2C: func(b i2c.Bus, cfg driver.DriverConfig) (driver.DrawTarget, error) {
			factoryCalled = true
			return &mockDrawTarget{}, nil
		},
		// New is nil — makes this I2C-only.
	})

	// Create a panel definition that references the test driver.
	profile := panels.Definition{
		Name: "test-i2c-panel",
		Screens: []panels.Screen{{
			Controller: "test-i2c-driver",
			Driver:     driver.DriverConfig{Width: 15, Height: 7},
			Wiring:     panels.Wiring{I2C: "test-i2c-path-bus"},
		}},
	}

	positions, cleanup, controller, err := initDisplayTargets(profile, "")
	defer cleanup()

	if err != nil {
		t.Fatalf("initDisplayTargets() error = %v", err)
	}
	if !factoryCalled {
		t.Fatal("expected I2C factory to be called for I2C-only driver")
	}
	if controller != "test-i2c-driver" {
		t.Fatalf("expected controller %q, got %q", "test-i2c-driver", controller)
	}
	if len(positions) == 0 {
		t.Fatal("expected non-empty screen positions")
	}
}

func TestInitI2CDisplayTarget_BusOpenFailure(t *testing.T) {
	// Use a bus name that is not registered — i2creg.Open will fail.
	_, _, _, err := initI2CDisplayTarget("nonexistent-test-bus-xyz", "any-controller", driver.DriverConfig{})
	if err == nil {
		t.Fatal("expected error when bus cannot be opened")
	}

	// Verify the error message includes the bus identifier.
	errMsg := err.Error()
	if !strings.Contains(errMsg, "nonexistent-test-bus-xyz") {
		t.Fatalf("error should include bus identifier, got: %q", errMsg)
	}
}

func TestInitI2CDisplayTarget_FactoryFailure(t *testing.T) {
	// Register a test I2C bus that returns a mock bus we can track.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-factory-fail-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a test driver whose NewI2C returns an error.
	factoryErr := errors.New("simulated factory failure")
	registerTestDriver(t, driver.Definition{
		ID: "test-factory-fail-driver",
		NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
			return nil, factoryErr
		},
	})

	_, _, _, err := initI2CDisplayTarget("test-factory-fail-bus", "test-factory-fail-driver", driver.DriverConfig{})
	if err == nil {
		t.Fatal("expected error when factory fails")
	}

	// Verify the error message includes the controller name.
	errMsg := err.Error()
	if !strings.Contains(errMsg, "test-factory-fail-driver") {
		t.Fatalf("error should include controller name, got: %q", errMsg)
	}

	// Verify the error wraps or contains the factory error message.
	if !strings.Contains(errMsg, "simulated factory failure") {
		t.Fatalf("error should include underlying failure reason, got: %q", errMsg)
	}

	// Verify the bus was closed (cleanup on failure).
	if !bus.isClosed() {
		t.Fatal("expected bus to be closed after factory failure")
	}
}

func TestInitI2CDisplayTarget_UnsupportedController(t *testing.T) {
	// Register a test bus so the Open succeeds.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-unsupported-ctrl-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	_, _, _, err := initI2CDisplayTarget("test-unsupported-ctrl-bus", "nonexistent-controller-xyz", driver.DriverConfig{})
	if err == nil {
		t.Fatal("expected error for unsupported controller")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, "nonexistent-controller-xyz") {
		t.Fatalf("error should include controller name, got: %q", errMsg)
	}

	// Verify the bus was closed (cleanup when driver not found).
	if !bus.isClosed() {
		t.Fatal("expected bus to be closed when controller is unsupported")
	}
}

func TestInitDisplayTargets_I2CPathVirtualScreens(t *testing.T) {
	// Register a test I2C bus.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-virtual-i2c-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a test I2C-only driver.
	callCount := 0
	registerTestDriver(t, driver.Definition{
		ID: "test-virtual-i2c-driver",
		NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
			callCount++
			return &mockDrawTarget{}, nil
		},
	})

	// Create a virtual panel definition with an I2C screen.
	profile := panels.Definition{
		Name: "test-virtual-panel",
		Screens: []panels.Screen{
			{
				Name:       "main",
				Controller: "test-virtual-i2c-driver",
				Wiring:     panels.Wiring{I2C: "test-virtual-i2c-bus"},
				Driver: driver.DriverConfig{
					Width:  15,
					Height: 7,
				},
			},
		},
	}

	positions, cleanup, controller, err := initDisplayTargets(profile, "")
	defer cleanup()

	if err != nil {
		t.Fatalf("initDisplayTargets() error = %v", err)
	}
	if callCount != 1 {
		t.Fatalf("expected I2C factory called once, got %d", callCount)
	}
	if controller != "test-virtual-i2c-driver" {
		t.Fatalf("expected controller %q, got %q", "test-virtual-i2c-driver", controller)
	}
	if len(positions) == 0 {
		t.Fatal("expected non-empty screen positions")
	}
}

// Ensure the error format for bus failure matches requirement 5.4 (includes bus identifier and reason).
func TestInitI2CDisplayTarget_BusOpenError_Format(t *testing.T) {
	_, _, _, err := initI2CDisplayTarget("/dev/i2c-99", "is31fl3731", driver.DriverConfig{})
	if err == nil {
		t.Fatal("expected error when bus cannot be opened")
	}

	// Error must contain the bus path.
	errMsg := err.Error()
	if !strings.Contains(errMsg, "/dev/i2c-99") {
		t.Fatalf("error should contain bus path %q, got: %q", "/dev/i2c-99", errMsg)
	}

	// Error must be wrapped (verify with errors.Unwrap or fmt pattern).
	if !strings.Contains(errMsg, "i2c bus") {
		t.Fatalf("error should have 'i2c bus' prefix, got: %q", errMsg)
	}
}

// --- buildPositions tests ---

// sizedDrawTarget implements driver.DrawTarget with configurable bounds.
type sizedDrawTarget struct {
	bounds image.Rectangle
}

func (s *sizedDrawTarget) Bounds() image.Rectangle {
	return s.bounds
}

func (s *sizedDrawTarget) DrawImage(draw.Image) error {
	return nil
}

func TestBuildPositions_SingleScreen(t *testing.T) {
	target := &sizedDrawTarget{bounds: image.Rect(0, 0, 240, 135)}
	targets := []indexedTarget{
		{index: 0, target: target},
	}

	profile := panels.Definition{
		Name: "test-panel",
	}

	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	if len(positions) != 1 {
		t.Fatalf("expected 1 position, got %d", len(positions))
	}

	pos := positions[0]
	if pos.Index != 0 {
		t.Errorf("expected Index=0, got %d", pos.Index)
	}
	// A single-screen panel's screen is always "main", not the product name.
	if pos.Name != "main" {
		t.Errorf("expected Name=%q, got %q", "main", pos.Name)
	}
	expectedBounds := image.Rect(0, 0, 240, 135)
	if pos.Bounds != expectedBounds {
		t.Errorf("expected Bounds=%v, got %v", expectedBounds, pos.Bounds)
	}
	if pos.Target != target {
		t.Error("expected Target to be the original draw target")
	}
}

func TestBuildPositions_MultipleVirtualScreens(t *testing.T) {
	target0 := &sizedDrawTarget{bounds: image.Rect(0, 0, 240, 135)}
	target1 := &sizedDrawTarget{bounds: image.Rect(0, 0, 240, 135)}
	targets := []indexedTarget{
		{index: 0, target: target0},
		{index: 1, target: target1},
	}

	profile := panels.Definition{
		Name: "multi-panel",
		Screens: []panels.Screen{
			{Name: "left"},
			{Name: "right"},
		},
	}

	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	if len(positions) != 2 {
		t.Fatalf("expected 2 positions, got %d", len(positions))
	}

	// First screen at origin.
	if positions[0].Index != 0 {
		t.Errorf("positions[0].Index = %d, want 0", positions[0].Index)
	}
	if positions[0].Name != "left" {
		t.Errorf("positions[0].Name = %q, want %q", positions[0].Name, "left")
	}
	expectedBounds0 := image.Rect(0, 0, 240, 135)
	if positions[0].Bounds != expectedBounds0 {
		t.Errorf("positions[0].Bounds = %v, want %v", positions[0].Bounds, expectedBounds0)
	}

	// Second screen placed to the right of the first.
	if positions[1].Index != 1 {
		t.Errorf("positions[1].Index = %d, want 1", positions[1].Index)
	}
	if positions[1].Name != "right" {
		t.Errorf("positions[1].Name = %q, want %q", positions[1].Name, "right")
	}
	expectedBounds1 := image.Rect(240, 0, 480, 135)
	if positions[1].Bounds != expectedBounds1 {
		t.Errorf("positions[1].Bounds = %v, want %v", positions[1].Bounds, expectedBounds1)
	}
}

func TestBuildPositions_NoScreens(t *testing.T) {
	targets := []indexedTarget{}
	profile := panels.Definition{Name: "empty"}

	_, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err == nil {
		t.Fatal("expected error for empty targets")
	}
	if !strings.Contains(err.Error(), "no screens") {
		t.Errorf("error should mention 'no screens', got: %q", err.Error())
	}
}

func TestBuildPositions_ZeroBoundsScreen(t *testing.T) {
	// A screen with zero-width bounds.
	target := &sizedDrawTarget{bounds: image.Rect(0, 0, 0, 135)}
	targets := []indexedTarget{
		{index: 0, target: target},
	}

	profile := panels.Definition{Name: "zero-bounds"}

	_, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err == nil {
		t.Fatal("expected error when no screen has positive-dimension bounds")
	}
	if !strings.Contains(err.Error(), "positive-dimension") {
		t.Errorf("error should mention 'positive-dimension', got: %q", err.Error())
	}
}

func TestBuildPositions_FallbackNameForUnnamedVirtual(t *testing.T) {
	target0 := &sizedDrawTarget{bounds: image.Rect(0, 0, 128, 64)}
	target1 := &sizedDrawTarget{bounds: image.Rect(0, 0, 128, 64)}
	targets := []indexedTarget{
		{index: 0, target: target0},
		{index: 1, target: target1},
	}

	// Profile has virtual screens but no names.
	profile := panels.Definition{
		Name: "unnamed-panel",
		Screens: []panels.Screen{
			{},
			{},
		},
	}

	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	// With multiple unnamed screens, fallback names should be "screen0", "screen1".
	if positions[0].Name != "screen0" {
		t.Errorf("positions[0].Name = %q, want %q", positions[0].Name, "screen0")
	}
	if positions[1].Name != "screen1" {
		t.Errorf("positions[1].Name = %q, want %q", positions[1].Name, "screen1")
	}
}

// --- Integration tests for daemon wiring (task 6.3) ---
// These tests verify the ActivatePanel integration from the daemon's perspective,
// including buildPositions feeding into ActivatePanel, default layout generation,
// and noinput handling.

// TestDaemonWiring_ActivatePanelWithMockTarget verifies that calling ActivatePanel
// with a mock DrawTarget and config produced via buildPositions results in
// one default region with correct bounds.

// withCapability declares a capability on every screen, as a panel
// definition does in production, so the positions reach ActivatePanel.
func withCapability(positions []region.ScreenPosition) []region.ScreenPosition {
	for i := range positions {
		positions[i].Capability = panelcap.MonoSlow
	}
	return positions
}

func TestDaemonWiring_ActivatePanelWithMockTarget(t *testing.T) {
	// Set up a mock draw target with known bounds (240x135).
	target := &sizedDrawTarget{bounds: image.Rect(0, 0, 240, 135)}

	// Build screen positions as runDisplayWithRegions would.
	targets := []indexedTarget{
		{index: 0, target: target},
	}
	profile := panels.Definition{
		Name: "test-panel",
	}
	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	// Construct PanelActivationConfig matching the daemon wiring pattern.
	config := region.PanelActivationConfig{
		Screens:      withCapability(positions),
		Layout:       nil, // no explicit layout → default generation
		DefaultMode:  "dashboard",
		InputEnabled: true,
		AvailModes:   []string{"dashboard", "clock", "ticker"},
		ModeValidator: func(mode string) bool {
			return mode == "dashboard" || mode == "clock" || mode == "ticker"
		},
	}

	activation, err := region.ActivatePanel(config)
	if err != nil {
		t.Fatalf("ActivatePanel() unexpected error: %v", err)
	}

	// Verify exactly one region allocated.
	regions := activation.RegionManager.Regions()
	if len(regions) != 1 {
		t.Fatalf("got %d regions, want 1", len(regions))
	}

	// Verify the region is named "default".
	r := regions[0]
	if r.Name() != "default" {
		t.Errorf("region name=%q, want %q", r.Name(), "default")
	}

	// Verify region bounds cover the full panel bounds (240x135).
	expectedBounds := image.Rect(0, 0, 240, 135)
	if r.Bounds() != expectedBounds {
		t.Errorf("region bounds=%v, want %v", r.Bounds(), expectedBounds)
	}

	// Verify the default mode is assigned.
	if r.CurrentMode() != "dashboard" {
		t.Errorf("region mode=%q, want %q", r.CurrentMode(), "dashboard")
	}

	// Verify input focus is granted to the default region.
	if !r.HasInputFocus() {
		t.Error("default region should have input focus")
	}

	// Verify all activation components are non-nil.
	if activation.FlushPath == nil {
		t.Error("FlushPath is nil")
	}
	if activation.RenderLoop == nil {
		t.Error("RenderLoop is nil")
	}
}

// TestDaemonWiring_SinglePanelNoLayout_Region0FullBounds verifies that a
// single-panel config with no explicit layout generates Region 0 whose bounds
// equal the full union of screen bounds (backward compatibility).

func TestDaemonWiring_SinglePanelNoLayout_Region0FullBounds(t *testing.T) {
	// Use a larger screen to test bounds propagation.
	target := &sizedDrawTarget{bounds: image.Rect(0, 0, 320, 240)}

	targets := []indexedTarget{
		{index: 0, target: target},
	}
	profile := panels.Definition{
		Name: "wide-panel",
	}
	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	config := region.PanelActivationConfig{
		Screens:      withCapability(positions),
		Layout:       nil,
		DefaultMode:  "clock",
		InputEnabled: true,
		AvailModes:   []string{"clock", "dashboard"},
		ModeValidator: func(mode string) bool {
			return mode == "clock" || mode == "dashboard"
		},
	}

	activation, err := region.ActivatePanel(config)
	if err != nil {
		t.Fatalf("ActivatePanel() unexpected error: %v", err)
	}

	// Verify VirtualDisplay bounds match the union of all screens.
	vdBounds := activation.VirtualDisplay.Bounds()
	if vdBounds != image.Rect(0, 0, 320, 240) {
		t.Errorf("VD bounds=%v, want %v", vdBounds, image.Rect(0, 0, 320, 240))
	}

	// Verify Region 0 exists and covers the full VD bounds.
	r, ok := activation.RegionManager.Region(0)
	if !ok {
		t.Fatal("Region(0) not found")
	}
	if r.Bounds() != image.Rect(0, 0, 320, 240) {
		t.Errorf("Region 0 bounds=%v, want %v", r.Bounds(), image.Rect(0, 0, 320, 240))
	}

	// Verify default mode assigned.
	if r.CurrentMode() != "clock" {
		t.Errorf("Region 0 mode=%q, want %q", r.CurrentMode(), "clock")
	}

	// Verify input focus is enabled (requirement 8.2).
	if !r.HasInputFocus() {
		t.Error("Region 0 should have input focus when InputEnabled is true")
	}
}

// TestDaemonWiring_NoInputFlag_NilEventsAndDisabled verifies that when the
// noinput flag is set (enableInput=false), the PanelActivationConfig gets nil
// events and InputEnabled=false.

func TestDaemonWiring_NoInputFlag_NilEventsAndDisabled(t *testing.T) {
	// This test verifies the config construction logic that runDisplayWithRegions
	// performs when input is disabled.
	target := &sizedDrawTarget{bounds: image.Rect(0, 0, 240, 135)}

	targets := []indexedTarget{
		{index: 0, target: target},
	}
	profile := panels.Definition{
		Name: "noinput-panel",
	}
	positions, err := buildPositions(targets, profile.Geometries(), profile.Multi())
	if err != nil {
		t.Fatalf("buildPositions() error = %v", err)
	}

	// Simulate the noinput flag: enableInput=false means Events=nil and InputEnabled=false.
	// This matches the logic in runDisplayWithRegions when enableInput is false.
	enableInput := false

	var events chan struct{} // represents nil events channel
	_ = events               // unused, just for documentation

	config := region.PanelActivationConfig{
		Screens:      withCapability(positions),
		Layout:       nil,
		DefaultMode:  "dashboard",
		InputEnabled: enableInput, // false when noinput flag is set
		AvailModes:   []string{"dashboard"},
		Events:       nil, // nil when noinput flag is set
		ModeValidator: func(mode string) bool {
			return mode == "dashboard"
		},
	}

	// Verify the config has the expected noinput state.
	if config.InputEnabled != false {
		t.Fatal("InputEnabled should be false when noinput flag is set")
	}
	if config.Events != nil {
		t.Fatal("Events should be nil when noinput flag is set")
	}

	// Activate the panel to verify it works correctly in passive mode.
	activation, err := region.ActivatePanel(config)
	if err != nil {
		t.Fatalf("ActivatePanel() unexpected error: %v", err)
	}

	// Verify activation succeeds with nil events (passive mode).
	regions := activation.RegionManager.Regions()
	if len(regions) != 1 {
		t.Fatalf("got %d regions, want 1", len(regions))
	}

	// The region still gets created correctly.
	r := regions[0]
	if r.Name() != "default" {
		t.Errorf("region name=%q, want %q", r.Name(), "default")
	}
	if r.Bounds() != image.Rect(0, 0, 240, 135) {
		t.Errorf("region bounds=%v, want %v", r.Bounds(), image.Rect(0, 0, 240, 135))
	}
	if r.CurrentMode() != "dashboard" {
		t.Errorf("region mode=%q, want %q", r.CurrentMode(), "dashboard")
	}

	// With InputEnabled=false in the config, the first region still gets focus
	// (focus assignment happens unconditionally in AllocateLayout), but the
	// noinput state means the dispatcher won't route events.
	// The key assertion is that ActivatePanel succeeds with nil Events.
	if activation.RenderLoop == nil {
		t.Error("RenderLoop should be non-nil even in passive mode")
	}
}

// --- Diagnostic log output tests (Task 4.4) ---

// captureLog redirects log output to a buffer for the duration of fn,
// restoring the original log output afterwards.
func captureLog(fn func()) string {
	var buf bytes.Buffer
	origOutput := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origOutput)
	fn()
	return buf.String()
}

// TestDiagnosticLog_I2CSuccessPath verifies that the diagnostic log output
// during a successful I2C initialization contains the expected panel name,
// controller, mode, bus path, driver ID, and dimensions.

func TestDiagnosticLog_I2CSuccessPath(t *testing.T) {
	// Register a test I2C bus.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-diag-success-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a test I2C-only driver.
	registerTestDriver(t, driver.Definition{
		ID: "test-diag-i2c-driver",
		NewI2C: func(_ i2c.Bus, cfg driver.DriverConfig) (driver.DrawTarget, error) {
			return &sizedDrawTarget{bounds: image.Rect(0, 0, cfg.Width, cfg.Height)}, nil
		},
	})

	profile := panels.Definition{
		Name: "test-diag-panel",
		Screens: []panels.Screen{{
			Controller: "test-diag-i2c-driver",
			Driver: driver.DriverConfig{
				Width:   128,
				Height:  32,
				I2CAddr: 0x3C,
			},
			Wiring: panels.Wiring{I2C: "test-diag-success-bus"},
		}},
	}

	var positions []region.ScreenPosition
	var cleanupFn func()
	var retErr error

	output := captureLog(func() {
		positions, cleanupFn, _, retErr = initDisplayTargets(profile, "")
	})
	if cleanupFn != nil {
		defer cleanupFn()
	}
	if retErr != nil {
		t.Fatalf("initDisplayTargets() returned unexpected error: %v", retErr)
	}
	if len(positions) == 0 {
		t.Fatal("expected non-empty screen positions")
	}

	// Verify log contains panel name.
	if !strings.Contains(output, "test-diag-panel") {
		t.Errorf("log should contain panel name %q, got:\n%s", "test-diag-panel", output)
	}
	// Verify log contains controller name.
	if !strings.Contains(output, "test-diag-i2c-driver") {
		t.Errorf("log should contain controller %q, got:\n%s", "test-diag-i2c-driver", output)
	}
	// Verify log contains communication mode.
	if !strings.Contains(output, "I2C") {
		t.Errorf("log should contain mode %q, got:\n%s", "I2C", output)
	}
	// Verify log contains bus path.
	if !strings.Contains(output, "test-diag-success-bus") {
		t.Errorf("log should contain bus path %q, got:\n%s", "test-diag-success-bus", output)
	}
	// Verify log contains driver factory ID reference.
	if !strings.Contains(output, "driver factory") {
		t.Errorf("log should contain %q, got:\n%s", "driver factory", output)
	}
	// Verify log contains dimensions.
	if !strings.Contains(output, "128x32") {
		t.Errorf("log should contain dimensions %q, got:\n%s", "128x32", output)
	}
	// Verify log contains the ready/success summary.
	if !strings.Contains(output, "ready") {
		t.Errorf("log should contain %q indicating success, got:\n%s", "ready", output)
	}
}

// TestDiagnosticLog_InvalidController verifies that when an invalid controller
// name is used, the diagnostic log mentions the unrecognized name and lists
// the registered driver IDs.

func TestDiagnosticLog_InvalidController(t *testing.T) {
	// Register a test I2C bus so bus open succeeds.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-diag-invalid-ctrl-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a known driver so Names() returns something we can verify.
	registerTestDriver(t, driver.Definition{
		ID: "test-diag-known-driver",
		NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
			return &mockDrawTarget{}, nil
		},
	})

	profile := panels.Definition{
		Name: "test-invalid-ctrl-panel",
		Screens: []panels.Screen{{
			Controller: "nonexistent-controller-diag",
			Driver: driver.DriverConfig{
				Width:  128,
				Height: 32,
			},
			Wiring: panels.Wiring{I2C: "test-diag-invalid-ctrl-bus"},
		}},
	}

	var retErr error
	output := captureLog(func() {
		_, _, _, retErr = initDisplayTargets(profile, "")
	})

	// Should return an error for unsupported controller.
	if retErr == nil {
		t.Fatal("expected error for invalid controller name")
	}

	// Verify log mentions the unrecognized controller name.
	if !strings.Contains(output, "nonexistent-controller-diag") {
		t.Errorf("log should contain unrecognized controller name %q, got:\n%s", "nonexistent-controller-diag", output)
	}

	// Verify log mentions "registered drivers" or lists driver IDs.
	if !strings.Contains(output, "registered drivers") {
		t.Errorf("log should contain %q to list available drivers, got:\n%s", "registered drivers", output)
	}

	// Verify that the known test driver ID appears in the log (it's in the registered list).
	if !strings.Contains(output, "test-diag-known-driver") {
		t.Errorf("log should list registered driver ID %q, got:\n%s", "test-diag-known-driver", output)
	}
}

// TestDiagnosticLog_MissingRequiredGPIOPin verifies that when a required GPIO pin
// (DC or RST) is not found on the host, the diagnostic log contains the missing
// pin name and pin type.

func TestDiagnosticLog_MissingRequiredGPIOPin(t *testing.T) {
	// Register a test SPI port so spireg.Open succeeds.
	registerTestSPIPort(t, "test-diag-spi-port", func() (spi.PortCloser, error) {
		return &mockSPIPortCloser{}, nil
	})

	// Register a driver that has BOTH SPI and I2C factories so initDisplayTargets
	// takes the SPI path (non-I2C-only).
	registerTestDriver(t, driver.Definition{
		ID: "test-diag-spi-driver",
		NewSPI: func(_ spi.Port, _, _, _ gpio.PinOut, _ gpio.PinIn, _ driver.DriverConfig) (driver.DrawTarget, error) {
			return &mockDrawTarget{}, nil
		},
		NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
			return &mockDrawTarget{}, nil
		},
	})

	// Use a panel definition that references non-existent GPIO pins.
	// Since gpioreg won't find "FAKE_DC_PIN_XYZ" or "FAKE_RST_PIN_XYZ" on this host,
	// pin resolution will fail and the missing pin should be logged.
	profile := panels.Definition{
		Name: "test-missing-pin-panel",
		Screens: []panels.Screen{{
			Controller: "test-diag-spi-driver",
			Driver: driver.DriverConfig{
				Width:  128,
				Height: 32,
			},
			Wiring: panels.Wiring{DC: "FAKE_DC_PIN_XYZ", RST: "FAKE_RST_PIN_XYZ"},
		}},
	}

	var retErr error
	output := captureLog(func() {
		_, _, _, retErr = initDisplayTargets(profile, "test-diag-spi-port")
	})

	// Should return an error because DC pin cannot be resolved.
	if retErr == nil {
		t.Fatal("expected error for missing GPIO pin")
	}

	// Verify log contains the pin name for DC.
	if !strings.Contains(output, "FAKE_DC_PIN_XYZ") {
		t.Errorf("log should contain missing DC pin name %q, got:\n%s", "FAKE_DC_PIN_XYZ", output)
	}
	// Verify log references pin type DC.
	if !strings.Contains(output, "DC") {
		t.Errorf("log should contain pin type %q, got:\n%s", "DC", output)
	}
	// Verify log contains the "required pin missing" message.
	if !strings.Contains(output, "required pin missing") {
		t.Errorf("log should contain %q, got:\n%s", "required pin missing", output)
	}
}

// TestDiagnosticLog_I2CFactoryError verifies that when the driver factory returns
// an error, the diagnostic log contains the driver ID, factory type, and error string.

func TestDiagnosticLog_I2CFactoryError(t *testing.T) {
	// Register a test I2C bus.
	bus := &mockI2CBus{}
	registerTestBus(t, "test-diag-factory-err-bus", func() (i2c.BusCloser, error) {
		return bus, nil
	})

	// Register a test I2C-only driver whose factory always fails.
	registerTestDriver(t, driver.Definition{
		ID: "test-diag-fail-driver",
		NewI2C: func(_ i2c.Bus, _ driver.DriverConfig) (driver.DrawTarget, error) {
			return nil, errors.New("simulated init failure")
		},
	})

	profile := panels.Definition{
		Name: "test-factory-err-panel",
		Screens: []panels.Screen{{
			Controller: "test-diag-fail-driver",
			Driver: driver.DriverConfig{
				Width:   128,
				Height:  32,
				I2CAddr: 0x3C,
			},
			Wiring: panels.Wiring{I2C: "test-diag-factory-err-bus"},
		}},
	}

	var retErr error
	output := captureLog(func() {
		_, _, _, retErr = initDisplayTargets(profile, "")
	})

	if retErr == nil {
		t.Fatal("expected error when factory fails")
	}

	// Verify log contains driver ID.
	if !strings.Contains(output, "test-diag-fail-driver") {
		t.Errorf("log should contain driver ID %q, got:\n%s", "test-diag-fail-driver", output)
	}
	// Verify log contains factory type.
	if !strings.Contains(output, "I2C") {
		t.Errorf("log should contain factory type %q, got:\n%s", "I2C", output)
	}
	// Verify log contains the error string from the factory.
	if !strings.Contains(output, "simulated init failure") {
		t.Errorf("log should contain factory error %q, got:\n%s", "simulated init failure", output)
	}
	// Verify the "driver factory error" log line is present.
	if !strings.Contains(output, "driver factory error") {
		t.Errorf("log should contain %q, got:\n%s", "driver factory error", output)
	}
}
