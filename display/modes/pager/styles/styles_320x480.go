package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 320x480 panels.

var GrayscaleFast320x480Style = def{
	name: "grayscale-fast-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds the grayscale-fast-320x480 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast320x480(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480TyperStyle = def{
	name: "grayscale-fast-320x480-typer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast320x480Typer},
}

// buildGrayscaleFast320x480Typer builds the grayscale-fast-320x480-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast320x480Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480SmoothStyle = def{
	name: "grayscale-fast-320x480-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast320x480Smooth},
}

// buildGrayscaleFast320x480Smooth builds the grayscale-fast-320x480-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast320x480Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480Style = def{
	name: "color-fast-320x480",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds the color-fast-320x480 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast320x480(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480TyperStyle = def{
	name: "color-fast-320x480-typer",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast320x480Typer},
}

// buildColorFast320x480Typer builds the color-fast-320x480-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast320x480Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480SmoothStyle = def{
	name: "color-fast-320x480-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 480, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast320x480Smooth},
}

// buildColorFast320x480Smooth builds the color-fast-320x480-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast320x480Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
