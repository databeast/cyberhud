package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 128x64 panels.

var MonoFast128x64Style = def{
	name: "mono-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds the mono-fast-128x64 style for
// a 1-bit panel with fast refresh (OLED): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x64(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64TyperStyle = def{
	name: "mono-fast-128x64-typer",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildMonoFast128x64Typer},
}

// buildMonoFast128x64Typer builds the mono-fast-128x64-typer sub-style for
// a 1-bit panel with fast refresh (OLED): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x64Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64SmoothStyle = def{
	name: "mono-fast-128x64-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildMonoFast128x64Smooth},
}

// buildMonoFast128x64Smooth builds the mono-fast-128x64-smooth sub-style for
// a 1-bit panel with fast refresh (OLED): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast128x64Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
