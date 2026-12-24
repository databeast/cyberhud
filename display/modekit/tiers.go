package modekit

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// TiersDown is the catalog's tiers from ceiling down to the smallest, one per
// distinct font, so a layout that tries each tier in turn never measures the
// same face twice. It is empty when ceiling is not a tier of the catalog.
func TiersDown(ctx style.StyleContext, ceiling tiercatalog.Tier) []tiercatalog.Tier {
	all := ctx.FontCatalog().Tiers()
	var out []tiercatalog.Tier
	seen := map[string]bool{}
	started := false
	for i := len(all) - 1; i >= 0; i-- {
		t := all[i]
		if t == ceiling {
			started = true
		}
		if !started {
			continue
		}
		id := ctx.Entry(t).FontID
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, t)
	}
	return out
}
