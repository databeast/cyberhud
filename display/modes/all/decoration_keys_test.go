package all

import (
	"testing"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// TestEveryModeListsTheDecorationKeys is the gate that the mode-universal
// decorations reach every mode: each registered mode's options list every
// border and wallpaper key, once registration runs from this package.
func TestEveryModeListsTheDecorationKeys(t *testing.T) {
	var want []decorations.Key
	want = append(want, border.Decoration.Keys()...)
	want = append(want, wallpaper.Decoration.Keys()...)
	defs := catalog.Definitions()
	if len(defs) == 0 {
		t.Fatal("no modes registered")
	}
	for _, d := range defs {
		have := map[string]int{}
		for _, o := range d.Options {
			have[o.Key]++
		}
		for _, k := range want {
			switch have[string(k)] {
			case 1:
			case 0:
				t.Errorf("mode %s does not list decoration key %s", d.ID, k)
			default:
				t.Errorf("mode %s lists decoration key %s %d times", d.ID, k, have[string(k)])
			}
		}
	}
}
