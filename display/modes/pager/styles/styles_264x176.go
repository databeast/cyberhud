package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	name: "mono-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.MonoSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow264x176(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	name: "grayscale-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.GrayscaleSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow264x176(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	name: "color-slow-264x176",
	reqs: style.SurfaceRequirements{MinWidth: 264, MinHeight: 176, Capability: style.ColorSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow264x176(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
