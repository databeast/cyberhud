package waveshare_1_44_test

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"

	// Side-effect imports to trigger init() registration.
	_ "github.com/databeast/cyberhud/hardware/driver/st7735s"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_1_44"
)

func TestWaveshare144NoExcludedModes(t *testing.T) {
	def, err := panels.Get("waveshare-1.44")
	if err != nil {
		t.Fatalf("panels.Get(\"waveshare-1.44\") error: %v", err)
	}

	// internal/cyberhudd's TestPanelDisplaysNoExclusionsListsEveryMode checks
	// that this gives the panel every registered mode.
	if len(def.Primary().Policy.Excluded) != 0 {
		t.Errorf("ExcludedModes = %v, want nil or empty", def.Primary().Policy.Excluded)
	}
}

func TestPanelRegistration(t *testing.T) {
	_, err := panels.Get("waveshare-1.44")
	if err != nil {
		t.Fatalf("panels.Get(\"waveshare-1.44\") error: %v", err)
	}

	names := panels.Names()
	found := false
	for _, n := range names {
		if n == "waveshare-1.44" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("panels.Names() does not include \"waveshare-1.44\", got %v", names)
	}
}

func TestPanelDefinitionFields(t *testing.T) {
	def, err := panels.Get("waveshare-1.44")
	if err != nil {
		t.Fatalf("panels.Get error: %v", err)
	}

	if def.Primary().Controller != "st7735s" {
		t.Errorf("Controller = %q, want %q", def.Primary().Controller, "st7735s")
	}
	if def.Primary().Driver.Width != 128 {
		t.Errorf("Config.Width = %d, want 128", def.Primary().Driver.Width)
	}
	if def.Primary().Driver.Height != 128 {
		t.Errorf("Config.Height = %d, want 128", def.Primary().Driver.Height)
	}
	if def.Primary().Driver.XOffset != 2 {
		t.Errorf("Config.XOffset = %d, want 2", def.Primary().Driver.XOffset)
	}
	if def.Primary().Driver.YOffset != 1 {
		t.Errorf("Config.YOffset = %d, want 1", def.Primary().Driver.YOffset)
	}

	wantMADCTL := driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR
	if def.Primary().Driver.MADCTL != wantMADCTL {
		t.Errorf("Config.MADCTL = 0x%02X, want 0x%02X", def.Primary().Driver.MADCTL, wantMADCTL)
	}

	if def.Primary().Wiring.DC != panels.GPIO25 {
		t.Errorf("DCPin = %q, want %q", def.Primary().Wiring.DC, panels.GPIO25)
	}
	if def.Primary().Wiring.RST != panels.GPIO27 {
		t.Errorf("RSTPin = %q, want %q", def.Primary().Wiring.RST, panels.GPIO27)
	}
	if def.Primary().Wiring.BL != panels.GPIO24 {
		t.Errorf("BLPin = %q, want %q", def.Primary().Wiring.BL, panels.GPIO24)
	}
	if def.Primary().Geometry().Capability.Mono() {
		t.Errorf("Monochrome = true, want false")
	}
}

func TestInputPinAssignments(t *testing.T) {
	def, err := panels.Get("waveshare-1.44")
	if err != nil {
		t.Fatalf("panels.Get error: %v", err)
	}

	want := map[input.ID]string{
		input.Up:    panels.GPIO6,
		input.Down:  panels.GPIO19,
		input.OK:    panels.GPIO13,
		input.But1:  panels.GPIO21,
		input.But2:  panels.GPIO20,
		input.But3:  panels.GPIO16,
		input.Left:  panels.GPIO5,
		input.Right: panels.GPIO26,
	}
	if len(def.Inputs) != len(want) {
		t.Fatalf("panel declares %d inputs, want %d: %+v", len(def.Inputs), len(want), def.Inputs)
	}
	for _, in := range def.Inputs {
		if in.Pin != want[in.ID] {
			t.Errorf("input %s pin = %q, want %q", in.ID, in.Pin, want[in.ID])
		}
		if in.Label == "" {
			t.Errorf("input %s has no label", in.ID)
		}
	}
}

func TestPinConflictReporting(t *testing.T) {
	def, err := panels.Get("waveshare-1.44")
	if err != nil {
		t.Fatalf("panels.Get error: %v", err)
	}

	notices := panels.PinNotices(def)
	if len(notices) != 1 {
		t.Fatalf("PinNotices() returned %d notices, want 1; got %v", len(notices), notices)
	}

	notice := notices[0]
	if !strings.Contains(notice, "GPIO13") {
		t.Errorf("notice does not contain \"GPIO13\": %q", notice)
	}
	if !strings.Contains(notice, "unavailable") {
		t.Errorf("notice does not contain \"unavailable\": %q", notice)
	}
	if !strings.Contains(notice, "input_ok") {
		t.Errorf("notice does not contain \"input_ok\": %q", notice)
	}

	report := panels.BuildPinReport(def)

	// GPIO13 connector should show conflict with the joystick press (OK).
	if !strings.Contains(report, "3-pin connector GPIO13") {
		t.Errorf("BuildPinReport missing \"3-pin connector GPIO13\"")
	}
	if !strings.Contains(report, "conflict") {
		t.Errorf("BuildPinReport missing \"conflict\" status")
	}
	if !strings.Contains(report, "input_ok") {
		t.Errorf("BuildPinReport missing \"input_ok\" conflict reference")
	}

	// GPIO18 connector should be free.
	if !strings.Contains(report, "3-pin connector GPIO18") {
		t.Errorf("BuildPinReport missing \"3-pin connector GPIO18\"")
	}

	// Find the GPIO18 line and verify it says "free".
	for _, line := range strings.Split(report, "\n") {
		if strings.Contains(line, "3-pin connector GPIO18") {
			if !strings.Contains(line, "free") {
				t.Errorf("GPIO18 connector line does not contain \"free\": %q", line)
			}
			break
		}
	}
}
