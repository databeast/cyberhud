package serial

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/serial/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

// The LED-matrix panels' serial aliases resolve to a style that fits them
// and draws the newest character.
func TestMatrixSerialAliasesFit(t *testing.T) {
	for _, name := range []string{"adafruit-13x9-is31fl3741", "adafruit-15x7-charlieplex", "adafruit-4120-charlieplex"} {
		t.Run(name, func(t *testing.T) {
			panel, err := panels.Get(name)
			if err != nil {
				t.Fatal(err)
			}
			d, ok := driver.Get(string(panel.Primary().Controller))
			if !ok {
				t.Fatalf("unknown controller %q", panel.Primary().Controller)
			}
			hints := textlayout.TextHints{
				PanelProduct: name, PixelWidth: panel.Primary().Driver.Width,
				PixelHeight: panel.Primary().Driver.Height, Capability: d.Capability,
			}
			res := style.ResolveStyle(serialRegistry, hints, "serial", "")
			if res.Reason != "alias" || res.Style.Supports(hints) == style.Unsupported {
				t.Fatalf("serial style %q (%s) does not support panel", res.Style.ID().Name(), res.Reason)
			}
			view := source.View{Snapshot: Snapshot{Lines: []string{"test"}}, Settings: source.SettingsOf(DefaultPolicy())}
			vd := res.Style.Build(view, style.NewStyleContext(hints, style.NoDecor()))
			if len(vd.Sprites) != 1 || vd.Sprites[0].Label != "serial character" {
				t.Fatalf("serial style did not render a character: %#v", vd.Sprites)
			}
		})
	}
}
