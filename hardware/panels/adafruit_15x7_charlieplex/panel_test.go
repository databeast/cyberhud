package adafruit_15x7_charlieplex_test

import (
	"strings"
	"testing"

	_ "github.com/databeast/cyberhud/hardware/driver/is31fl3731"

	"github.com/databeast/cyberhud/hardware/panels"
)

func TestPanelDefinitionMetadata(t *testing.T) {
	t.Run("retrievable via case-insensitive Get", func(t *testing.T) {
		variants := []string{
			"adafruit-15x7-charlieplex",
			"Adafruit-15x7-Charlieplex",
			"ADAFRUIT-15X7-CHARLIEPLEX",
			"  adafruit-15x7-charlieplex  ",
		}
		for _, name := range variants {
			def, err := panels.Get(name)
			if err != nil {
				t.Fatalf("Get(%q) returned error: %v", name, err)
			}
			if !strings.EqualFold(def.Name, "adafruit-15x7-charlieplex") {
				t.Errorf("Get(%q) returned Name=%q, want %q", name, def.Name, "adafruit-15x7-charlieplex")
			}
		}
	})

	t.Run("controller and dimensions", func(t *testing.T) {
		def, err := panels.Get("adafruit-15x7-charlieplex")
		if err != nil {
			t.Fatalf("Get returned error: %v", err)
		}
		if def.Primary().Controller != "is31fl3731" {
			t.Errorf("Controller = %q, want %q", def.Primary().Controller, "is31fl3731")
		}
		if def.Primary().Driver.Width != 15 {
			t.Errorf("Config.Width = %d, want 15", def.Primary().Driver.Width)
		}
		if def.Primary().Driver.Height != 7 {
			t.Errorf("Config.Height = %d, want 7", def.Primary().Driver.Height)
		}
	})

	t.Run("Monochrome is false after normalization", func(t *testing.T) {
		def, err := panels.Get("adafruit-15x7-charlieplex")
		if err != nil {
			t.Fatalf("Get returned error: %v", err)
		}
		if def.Primary().Geometry().Capability.Mono() {
			t.Errorf("Capability.Mono() = true, want false")
		}
	})

	t.Run("all pin fields are empty strings", func(t *testing.T) {
		def, err := panels.Get("adafruit-15x7-charlieplex")
		if err != nil {
			t.Fatalf("Get returned error: %v", err)
		}
		if def.Primary().Wiring.DC != "" {
			t.Errorf("DCPin = %q, want empty string", def.Primary().Wiring.DC)
		}
		if def.Primary().Wiring.RST != "" {
			t.Errorf("RSTPin = %q, want empty string", def.Primary().Wiring.RST)
		}
		if def.Primary().Wiring.Busy != "" {
			t.Errorf("BusyPin = %q, want empty string", def.Primary().Wiring.Busy)
		}
		if def.Primary().Wiring.BL != "" {
			t.Errorf("BLPin = %q, want empty string", def.Primary().Wiring.BL)
		}
	})
}
