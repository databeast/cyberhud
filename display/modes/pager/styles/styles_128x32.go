package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 128x32 panels.

var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildMonoFast128x32},
}

// buildMonoFast128x32 builds the mono-fast-128x32 style for
// a 1-bit panel with fast refresh (OLED): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x32(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x32TyperStyle = def{
	name: "mono-fast-128x32-typer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildMonoFast128x32Typer},
}

// buildMonoFast128x32Typer builds the mono-fast-128x32-typer sub-style for
// a 1-bit panel with fast refresh (OLED): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x32Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x32SmoothStyle = def{
	name: "mono-fast-128x32-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildMonoFast128x32Smooth},
}

// buildMonoFast128x32Smooth builds the mono-fast-128x32-smooth sub-style for
// a 1-bit panel with fast refresh (OLED): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x32Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
