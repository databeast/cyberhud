package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	name: "mono-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.MonoSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds the mono-slow-212x104 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow212x104(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104Style = def{
	name: "grayscale-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildGrayscaleSlow212x104},
}

// buildGrayscaleSlow212x104 builds the grayscale-slow-212x104 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow212x104(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104Style = def{
	name: "color-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildColorSlow212x104},
}

// buildColorSlow212x104 builds the color-slow-212x104 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow212x104(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
