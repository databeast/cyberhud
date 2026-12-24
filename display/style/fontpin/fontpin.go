// Package fontpin is the one way a style uses a font the region's tier lookup
// did not choose. It is deliberately not the easy path: it lives in its own
// package, StyleContext has no shortcut to it, it takes a font ID constant,
// and it demands a reason, which the view's StyleReport records.
package fontpin

import (
	"fmt"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	fonts "github.com/databeast/cyberhud/display/surface/fonts"
)

// Pinned is a face a style uses although the region's catalog did not choose
// it, with its metrics for layout.
type Pinned struct {
	Face    fonts.Face
	Metrics layout.Metrics // carries the pin reason (Metrics.PinReason)
}

// Pin returns the face id, recording reason in the view's style report
// through ctx.NotePin.
//
// It panics on an empty reason, and on an id no face is registered under:
// both are mistakes in the style, not conditions to handle at runtime.
func Pin(ctx style.StyleContext, id fonts.ID, reason string) Pinned {
	if reason == "" {
		panic(fmt.Sprintf("fontpin: font %q pinned with no reason", id))
	}
	face, ok := fonts.Get(string(id))
	if !ok {
		panic(fmt.Sprintf("fontpin: no font registered as %q", id))
	}
	ctx.NotePin(reason)
	m := face.Metrics()
	return Pinned{
		Face:    face,
		Metrics: layout.NewMetrics(m.GlyphAdvance, m.GlyphWidth, m.RowHeight, id).WithPin(reason),
	}
}

// Measure returns the metrics of face id without pinning it, for a style that
// must know whether a pinned face would fit before it decides to use it. It
// records nothing: a style that goes on to draw in the face pins it with Pin.
//
// It panics on an id no face is registered under, as Pin does.
func Measure(id fonts.ID) fonts.Metrics {
	face, ok := fonts.Get(string(id))
	if !ok {
		panic(fmt.Sprintf("fontpin: no font registered as %q", id))
	}
	return face.Metrics()
}

// Families returns every registered face of the named families (faces whose
// ID starts with a family name), tallest first, recording reason once. Ties
// in height keep the order the families are named in, then ID order. It reads
// fonts.ListAll, so families registered by name can be pinned too.
//
// It panics on an empty reason.
func Families(ctx style.StyleContext, reason string, families ...string) []fonts.Face {
	if reason == "" {
		panic(fmt.Sprintf("fontpin: families %q pinned with no reason", families))
	}
	rank := func(id string) int {
		id = strings.ToLower(id)
		for i, f := range families {
			if strings.HasPrefix(id, strings.ToLower(f)) {
				return i
			}
		}
		return -1
	}
	var out []fonts.Face
	for _, f := range fonts.ListAll() {
		if rank(f.ID()) >= 0 {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if ha, hb := a.Metrics().GlyphHeight, b.Metrics().GlyphHeight; ha != hb {
			return ha > hb
		}
		if ra, rb := rank(a.ID()), rank(b.ID()); ra != rb {
			return ra < rb
		}
		return a.ID() < b.ID()
	})
	ctx.NotePin(reason)
	return out
}
