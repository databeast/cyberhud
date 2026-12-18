package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow264x176(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow264x176(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow264x176(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
