package attract_waveform

import (
	"testing"

	"github.com/databeast/cyberhud/display/style"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_3_5_lcd_a"
)

func TestPanelStyleAlias(t *testing.T) {
	name, ok := style.LookupCompound("waveshare-3.5-lcd-a", "", "attract_waveform")
	if !ok || waveformRegistry.Lookup(name) == nil {
		t.Fatalf("unresolved panel style alias %q", name)
	}
}
