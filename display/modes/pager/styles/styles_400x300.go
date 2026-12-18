package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 400x300 panels.

var MonoSlow400x300Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds the mono-slow-400x300 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow400x300(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow400x300Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleSlow400x300},
}

// buildGrayscaleSlow400x300 builds the grayscale-slow-400x300 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow400x300(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow400x300Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorSlow400x300},
}

// buildColorSlow400x300 builds the color-slow-400x300 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow400x300(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
