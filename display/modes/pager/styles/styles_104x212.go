package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 104x212 panels.

var MonoSlow104x212Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoSlow104x212},
}

// buildMonoSlow104x212 builds the mono-slow-104x212 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow104x212(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleSlow104x212},
}

// buildGrayscaleSlow104x212 builds the grayscale-slow-104x212 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow104x212(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorSlow104x212},
}

// buildColorSlow104x212 builds the color-slow-104x212 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow104x212(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
