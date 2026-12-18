package waveshare_triple_screen_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"testing/quick"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"

	_ "github.com/databeast/cyberhud/hardware/driver/st7735s"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_triple_screen"
)

func triple(t *testing.T) panels.Definition {
	t.Helper()
	def, err := panels.Get("waveshare-triple-screen")
	if err != nil {
		t.Fatalf("panels.Get(\"waveshare-triple-screen\") returned error: %v", err)
	}
	return def
}

func TestPanelRegistration(t *testing.T) {
	t.Run("name appears in Names()", func(t *testing.T) {
		found := false
		for _, n := range panels.Names() {
			if strings.EqualFold(n, "waveshare-triple-screen") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("panels.Names() = %v, want it to contain %q", panels.Names(), "waveshare-triple-screen")
		}
	})

	t.Run("controller is virtual", func(t *testing.T) {
		if got := triple(t).ControllerName(); got != "virtual" {
			t.Errorf("ControllerName() = %q, want %q", got, "virtual")
		}
	})

	t.Run("three screens", func(t *testing.T) {
		def := triple(t)
		if len(def.Screens) != 3 || !def.Multi() {
			t.Errorf("len(Screens) = %d, Multi = %v; want 3, true", len(def.Screens), def.Multi())
		}
	})
}

// screenWant is what one of the panel's screens is declared as.
type screenWant struct {
	name         string
	controller   panels.Controller
	spi          string
	width        int
	height       int
	madctl       uint8
	xOff, yOff   int
	dc, rst, bl  panels.Pin
	defaultMode  string
	screenNumber int
}

func checkScreen(t *testing.T, want screenWant) {
	t.Helper()
	def := triple(t)
	if len(def.Screens) <= want.screenNumber {
		t.Fatalf("panel has %d screens, need at least %d", len(def.Screens), want.screenNumber+1)
	}
	s := def.Screens[want.screenNumber]
	if s.Name != want.name {
		t.Errorf("Name = %q, want %q", s.Name, want.name)
	}
	if s.Controller != want.controller {
		t.Errorf("Controller = %q, want %q", s.Controller, want.controller)
	}
	if got := s.Wiring.SPI.String(); got != want.spi {
		t.Errorf("SPI = %q, want %q", got, want.spi)
	}
	if s.Driver.Width != want.width || s.Driver.Height != want.height {
		t.Errorf("size = %dx%d, want %dx%d", s.Driver.Width, s.Driver.Height, want.width, want.height)
	}
	if s.Driver.MADCTL != want.madctl {
		t.Errorf("MADCTL = 0x%02X, want 0x%02X", s.Driver.MADCTL, want.madctl)
	}
	if s.Driver.XOffset != want.xOff || s.Driver.YOffset != want.yOff {
		t.Errorf("offset = (%d,%d), want (%d,%d)", s.Driver.XOffset, s.Driver.YOffset, want.xOff, want.yOff)
	}
	if s.Wiring.DC != want.dc || s.Wiring.RST != want.rst || s.Wiring.BL != want.bl {
		t.Errorf("pins DC/RST/BL = %q/%q/%q, want %q/%q/%q",
			s.Wiring.DC, s.Wiring.RST, s.Wiring.BL, want.dc, want.rst, want.bl)
	}
	if s.Policy.Default != want.defaultMode {
		t.Errorf("default mode = %q, want %q", s.Policy.Default, want.defaultMode)
	}
}

func TestCenterMainScreen(t *testing.T) {
	checkScreen(t, screenWant{
		name: "main", controller: "st7789", spi: "SPI1.0",
		width: 240, height: 240, madctl: driver.MadctlMX,
		dc: panels.GPIO22, rst: panels.GPIO27, bl: panels.GPIO19,
		defaultMode: "menu", screenNumber: 0,
	})
}

func TestLeftAuxScreen(t *testing.T) {
	checkScreen(t, screenWant{
		name: "left-aux", controller: "st7735s", spi: "SPI0.0",
		width: 160, height: 80, madctl: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, xOff: 1, yOff: 26,
		dc: panels.GPIO4, rst: panels.GPIO24, bl: panels.GPIO13,
		defaultMode: "stemma", screenNumber: 1,
	})
}

func TestRightAuxScreen(t *testing.T) {
	checkScreen(t, screenWant{
		name: "right-aux", controller: "st7735s", spi: "SPI0.1",
		width: 160, height: 80, madctl: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, xOff: 1, yOff: 26,
		dc: panels.GPIO5, rst: panels.GPIO23, bl: panels.GPIO12,
		defaultMode: "gpio", screenNumber: 2,
	})
}

func TestInputPins(t *testing.T) {
	in := triple(t).Inputs
	if in.Key1 != panels.GPIO25 || in.Key2 != panels.GPIO26 {
		t.Errorf("Key1/Key2 = %q/%q, want %q/%q", in.Key1, in.Key2, panels.GPIO25, panels.GPIO26)
	}
	for name, pin := range map[string]string{
		"Key3": in.Key3, "JoyUp": in.JoyUp, "JoyDown": in.JoyDown, "JoyLeft": in.JoyLeft,
		"JoyRight": in.JoyRight, "JoyPressed": in.JoyPressed,
	} {
		if pin != "" {
			t.Errorf("%s = %q, want empty", name, pin)
		}
	}
	if !in.Any() {
		t.Errorf("Inputs.Any() = false, want true")
	}
}

func TestPinConflicts(t *testing.T) {
	def := triple(t)

	notices := panels.PinNotices(def)
	if len(notices) != 2 {
		t.Fatalf("len(PinNotices) = %d, want 2; notices: %v", len(notices), notices)
	}
	for _, want := range [][2]string{{"GPIO13", "display1_bl"}, {"GPIO18", "display0_cs"}} {
		found := false
		for _, n := range notices {
			if strings.Contains(n, want[0]) && strings.Contains(n, want[1]) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("no notice contains both %q and %q; notices: %v", want[0], want[1], notices)
		}
	}

	report := panels.BuildPinReport(def)
	for _, gpio := range []string{"GPIO13", "GPIO18"} {
		found := false
		for _, line := range strings.Split(report, "\n") {
			if strings.Contains(line, "3-pin connector "+gpio) && strings.Contains(line, "status=conflict") {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("BuildPinReport missing a conflict line for 3-pin connector %s;\nreport:\n%s", gpio, report)
		}
	}
}

func TestProperty_InputPinsAny(t *testing.T) {
	property := func(pins panels.InputPins) bool {
		expected := pins.Key1 != "" || pins.Key2 != "" || pins.Key3 != "" ||
			pins.JoyUp != "" || pins.JoyDown != "" || pins.JoyLeft != "" ||
			pins.JoyRight != "" || pins.JoyPressed != ""
		return pins.Any() == expected
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 100}); err != nil {
		t.Errorf("property failed: %v", err)
	}
}

func TestProperty_UnknownPanelReturnsError(t *testing.T) {
	known := map[string]bool{}
	for _, n := range panels.Names() {
		known[n] = true
	}
	prop := func(name string) bool {
		if known[strings.ToLower(strings.TrimSpace(name))] {
			return true
		}
		_, err := panels.Get(name)
		return err != nil
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Errorf("property failed: %v", err)
	}
}

// PinNotices reports each cyberhud output connector (GPIO13, GPIO18) that any
// screen's control pins, or a multi-screen panel's SPI buses, claim.
func TestProperty_PinConflictCount(t *testing.T) {
	pinPool := []panels.Pin{
		"",
		panels.GPIO4, panels.GPIO5, panels.GPIO6,
		panels.GPIO12, panels.GPIO13, panels.GPIO17,
		panels.GPIO18, panels.GPIO19, panels.GPIO22,
		panels.GPIO23, panels.GPIO24, panels.GPIO25,
		panels.GPIO27,
	}
	spiOptions := []panels.SPIDevice{panels.SPI(0, 0), panels.SPI(0, 1), panels.SPI(1, 0), panels.SPI(1, 1)}
	spiPins := map[panels.SPIDevice][]string{
		panels.SPI(0, 0): {panels.GPIO10, panels.GPIO11, panels.GPIO8},
		panels.SPI(0, 1): {panels.GPIO10, panels.GPIO11, panels.GPIO7},
		panels.SPI(1, 0): {panels.GPIO20, panels.GPIO21, panels.GPIO18},
		panels.SPI(1, 1): {panels.GPIO20, panels.GPIO21, panels.GPIO17},
	}

	prop := func(seed int64) bool {
		rng := rand.New(rand.NewSource(seed))
		numScreens := rng.Intn(3) + 1
		def := panels.Definition{Name: fmt.Sprintf("test-panel-%d", seed)}
		for i := 0; i < numScreens; i++ {
			def.Screens = append(def.Screens, panels.Screen{
				Name:       fmt.Sprintf("screen-%d", i),
				Controller: "st7789",
				Wiring: panels.Wiring{
					SPI: spiOptions[rng.Intn(len(spiOptions))],
					DC:  pinPool[rng.Intn(len(pinPool))],
					RST: pinPool[rng.Intn(len(pinPool))],
					BL:  pinPool[rng.Intn(len(pinPool))],
				},
			})
		}

		claimed := map[string]bool{}
		for _, s := range def.Screens {
			if def.Multi() {
				for _, p := range spiPins[s.Wiring.SPI] {
					claimed[p] = true
				}
			}
			for _, p := range []panels.Pin{s.Wiring.DC, s.Wiring.RST, s.Wiring.BL} {
				if p != "" {
					claimed[string(p)] = true
				}
			}
		}
		want := 0
		for _, p := range []string{panels.GPIO13, panels.GPIO18} {
			if claimed[p] {
				want++
			}
		}

		notices := panels.PinNotices(def)
		if len(notices) != want {
			t.Logf("seed=%d screens=%+v want=%d notices=%v", seed, def.Screens, want, notices)
			return false
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 100}); err != nil {
		t.Errorf("property failed: %v", err)
	}
}
