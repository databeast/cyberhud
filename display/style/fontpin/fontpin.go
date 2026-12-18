// Package fontpin is the one way a style uses a font the region's tier lookup
// did not choose. It is deliberately not the easy path: it lives in its own
// package, StyleContext has no shortcut to it, it takes a font ID constant,
// and it demands a reason, which the view's StyleReport records.
package fontpin

import (
	"fmt"

	"github.com/databeast/cyberhud/display/style/layout"
	fonts "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// Pin returns the metrics of the face id, recording reason as why it is
// pinned. cat is the region's catalog the pin goes past; the face is used
// whether or not the catalog would have chosen it, which is the point.
//
// It panics on an empty reason, and on an id no face is registered under:
// both are mistakes in the style, not conditions to handle at runtime.
func Pin(cat tiercatalog.Catalog, id fonts.ID, reason string) layout.Metrics {
	_ = cat
	if reason == "" {
		panic(fmt.Sprintf("fontpin: font %q pinned with no reason", id))
	}
	face, ok := fonts.Get(string(id))
	if !ok {
		panic(fmt.Sprintf("fontpin: no font registered as %q", id))
	}
	m := face.Metrics()
	return layout.NewMetrics(m.GlyphAdvance, m.GlyphWidth, m.RowHeight, id).WithPin(reason)
}
