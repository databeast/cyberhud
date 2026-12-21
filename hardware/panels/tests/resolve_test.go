package tests_test

import (
	"testing"

	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

func TestResolveOverrides(t *testing.T) {
	p, err := panels.Resolve("waveshare-1.3hat", panels.Overrides{Width: 240, Height: 320, MADCTL: "0x28", XOffset: 2, YOffset: 4, DCPin: "GPIO9", RSTPin: "GPIO11", BLPin: "none"})
	if err != nil {
		t.Fatalf("Resolve() error=%v", err)
	}
	if p.Primary().Driver.Width != 240 || p.Primary().Driver.Height != 320 {
		t.Fatalf("unexpected size: %+v", p.Primary().Driver)
	}
	if p.Primary().Driver.MADCTL != 0x28 {
		t.Fatalf("unexpected MADCTL: 0x%02X", p.Primary().Driver.MADCTL)
	}
	if p.Primary().Driver.XOffset != 2 || p.Primary().Driver.YOffset != 4 {
		t.Fatalf("unexpected offsets: %+v", p.Primary().Driver)
	}
	if p.Primary().Wiring.DC != "GPIO9" || p.Primary().Wiring.RST != "GPIO11" {
		t.Fatalf("unexpected pin overrides: dc=%s rst=%s", p.Primary().Wiring.DC, p.Primary().Wiring.RST)
	}
	if p.Primary().Wiring.BL != "" {
		t.Fatalf("expected BLPin disabled, got %q", p.Primary().Wiring.BL)
	}
}
