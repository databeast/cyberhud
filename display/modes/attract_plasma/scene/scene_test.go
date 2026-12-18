package scene

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attract_plasma/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// A panel of a few pixels shows only the field's crests, so some pixels
// stay dark.
func TestUltraLowResLeavesDarkPixels(t *testing.T) {
	sc := With(source.DefaultPolicy())
	c := kit.NewCanvas(16, 8, sc, false)
	c.T, c.Depth = 1.2, panelcap.DepthColor
	sc.Draw(c)
	dark := 0
	for y := 0; y < c.H; y++ {
		for x := 0; x < c.W; x++ {
			if p := c.Back.RGBAAt(x, y); p.R == 0 && p.G == 0 && p.B == 0 {
				dark++
			}
		}
	}
	if dark == 0 {
		t.Fatal("expected some dark pixels for ultra-low-res plasma output")
	}
}
