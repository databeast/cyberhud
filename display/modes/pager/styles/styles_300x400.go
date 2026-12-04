package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 300x400 panels.

var MonoSlow300x400Style = def{
	name: "mono-slow-300x400",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.MonoSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildMonoSlow300x400},
}

// buildMonoSlow300x400 builds the mono-slow-300x400 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow300x400(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400Style = def{
	name: "grayscale-slow-300x400",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.GrayscaleSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildGrayscaleSlow300x400},
}

// buildGrayscaleSlow300x400 builds the grayscale-slow-300x400 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow300x400(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400Style = def{
	name: "color-slow-300x400",
	reqs: style.SurfaceRequirements{MinWidth: 300, MinHeight: 400, Capability: style.ColorSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildColorSlow300x400},
}

// buildColorSlow300x400 builds the color-slow-300x400 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow300x400(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
