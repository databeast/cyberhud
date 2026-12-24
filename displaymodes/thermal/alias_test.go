package thermal

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

func TestWaveshare144ThermalStyleAlias(t *testing.T) {
	hints := textlayout.TextHints{
		PanelProduct: "waveshare-1.44", PixelWidth: 128, PixelHeight: 128, Capability: panelcap.ColorFast,
	}
	res := style.ResolveStyle(thermalRegistry, hints, "thermal", "")
	if res.Style.ID().Name() != "color-fast-128x128-minimal" || res.Reason != "alias" {
		t.Fatalf("resolved style = %q (%s), want color-fast-128x128-minimal (alias)", res.Style.ID().Name(), res.Reason)
	}
}

// A region sliced out of a screen carries the screen's product, but the
// product's alias names a style for the whole screen. The region must get a
// style that fits it, not the alias.
func TestAliasIgnoredForRegionTooSmallForIt(t *testing.T) {
	hints := textlayout.TextHints{
		PanelProduct: "waveshare-1.44", PixelWidth: 64, PixelHeight: 64, Capability: panelcap.ColorFast,
	}
	res := style.ResolveStyle(thermalRegistry, hints, "thermal", "")
	if res.Reason != "fitness" || res.Style.ID().Name() == "color-fast-128x128-minimal" {
		t.Fatalf("resolved style = %q (%s), want a fitness pick, not the 128x128 alias", res.Style.ID().Name(), res.Reason)
	}
}

// Every panel's thermal alias resolves, and fits the screen it is for.
func TestThermalAliasesFitDefaultPanel(t *testing.T) {
	for _, panel := range panels.All() {
		for _, screen := range panel.Screens {
			name := screen.Name
			if !panel.Multi() {
				name = ""
			}
			if _, ok := style.LookupCompound(panel.Name, name, "thermal"); !ok {
				continue
			}
			d, ok := driver.Get(string(screen.Controller))
			if !ok {
				t.Errorf("%s/%s: unknown controller %q", panel.Name, name, screen.Controller)
				continue
			}
			hints := textlayout.TextHints{
				PanelProduct: panel.Name, ScreenName: name, PixelWidth: screen.Driver.Width,
				PixelHeight: screen.Driver.Height, Capability: d.Capability,
			}
			res := style.ResolveStyle(thermalRegistry, hints, "thermal", "")
			if res.Reason != "alias" || res.Style.Supports(hints) == style.Unsupported {
				t.Errorf("%s/%s: thermal style %q (%s) does not fit %dx%d capability %s",
					panel.Name, name, res.Style.ID().Name(), res.Reason, screen.Driver.Width, screen.Driver.Height, d.Capability)
			}
		}
	}
}
