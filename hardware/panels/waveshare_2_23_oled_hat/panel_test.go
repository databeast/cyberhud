package waveshare_2_23_oled_hat_test

import (
	"testing"

	"github.com/databeast/cyberhud/hardware/panels"

	// Side-effect imports to trigger init() registration.
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1305"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_2_23_oled_hat"
)

func TestI2CPanelDefinition(t *testing.T) {
	def, err := panels.Get("waveshare-2.23-oled-hat-i2c")
	if err != nil {
		t.Fatalf("panels.Get(i2c) error: %v", err)
	}

	if def.Name != "waveshare-2.23-oled-hat-i2c" {
		t.Errorf("Name = %q, want %q", def.Name, "waveshare-2.23-oled-hat-i2c")
	}
	if def.Primary().Controller != "ssd1305" {
		t.Errorf("Controller = %q, want %q", def.Primary().Controller, "ssd1305")
	}
	if !def.Primary().Geometry().Capability.Mono() {
		t.Errorf("Monochrome = false, want true")
	}
	if def.Primary().Driver.Width != 128 {
		t.Errorf("Config.Width = %d, want 128", def.Primary().Driver.Width)
	}
	if def.Primary().Driver.Height != 32 {
		t.Errorf("Config.Height = %d, want 32", def.Primary().Driver.Height)
	}
	if def.Primary().Driver.I2CAddr != 0x3C {
		t.Errorf("Config.I2CAddr = 0x%02X, want 0x3C", def.Primary().Driver.I2CAddr)
	}
	if def.Primary().Wiring.I2C != "/dev/i2c-1" {
		t.Errorf("I2CBus = %q, want %q", def.Primary().Wiring.I2C, "/dev/i2c-1")
	}
	if def.Primary().Wiring.DC != "" {
		t.Errorf("DCPin = %q, want empty", def.Primary().Wiring.DC)
	}
	if def.Primary().Wiring.RST != "" {
		t.Errorf("RSTPin = %q, want empty", def.Primary().Wiring.RST)
	}
	if def.Primary().Wiring.BL != "" {
		t.Errorf("BLPin = %q, want empty", def.Primary().Wiring.BL)
	}
	if def.Primary().Wiring.Busy != "" {
		t.Errorf("BusyPin = %q, want empty", def.Primary().Wiring.Busy)
	}
}

func TestSPIPanelDefinition(t *testing.T) {
	def, err := panels.Get("waveshare-2.23-oled-hat-spi")
	if err != nil {
		t.Fatalf("panels.Get(spi) error: %v", err)
	}

	if def.Name != "waveshare-2.23-oled-hat-spi" {
		t.Errorf("Name = %q, want %q", def.Name, "waveshare-2.23-oled-hat-spi")
	}
	if def.Primary().Controller != "ssd1305" {
		t.Errorf("Controller = %q, want %q", def.Primary().Controller, "ssd1305")
	}
	if !def.Primary().Geometry().Capability.Mono() {
		t.Errorf("Monochrome = false, want true")
	}
	if def.Primary().Driver.Width != 128 {
		t.Errorf("Config.Width = %d, want 128", def.Primary().Driver.Width)
	}
	if def.Primary().Driver.Height != 32 {
		t.Errorf("Config.Height = %d, want 32", def.Primary().Driver.Height)
	}
	if def.Primary().Wiring.DC != panels.GPIO24 {
		t.Errorf("DCPin = %q, want %q", def.Primary().Wiring.DC, panels.GPIO24)
	}
	if def.Primary().Wiring.RST != panels.GPIO25 {
		t.Errorf("RSTPin = %q, want %q", def.Primary().Wiring.RST, panels.GPIO25)
	}
	if def.Primary().Wiring.BL != panels.GPIO18 {
		t.Errorf("BLPin = %q, want %q", def.Primary().Wiring.BL, panels.GPIO18)
	}
}

func TestPanelNamesIncludesBothVariants(t *testing.T) {
	names := panels.Names()

	found := map[string]bool{
		"waveshare-2.23-oled-hat-i2c": false,
		"waveshare-2.23-oled-hat-spi": false,
	}

	for _, n := range names {
		if _, ok := found[n]; ok {
			found[n] = true
		}
	}

	for name, present := range found {
		if !present {
			t.Errorf("panels.Names() missing %q", name)
		}
	}
}
