package doccheck

import (
	"sort"

	"github.com/databeast/cyberhud/display/catalog"
	_ "github.com/databeast/cyberhud/display/modes/all"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

// The documentation gates read what is registered, the way the daemon sees it,
// rather than scraping Go source for registration calls.

// userModes is every registered display mode, in catalog order. The hardware
// test modes are user-facing too, so none is left out.
func userModes() []catalog.Definition { return catalog.Definitions() }

// allPanels is every registered panel, by name.
func allPanels() []panels.Definition {
	all := panels.All()
	out := make([]panels.Definition, 0, len(all))
	for _, d := range all {
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
