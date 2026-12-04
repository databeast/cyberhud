package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 80x160 panels.

var GrayscaleFast80x160Style = def{
	name: "grayscale-fast-80x160",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast80x160(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160TyperStyle = def{
	name: "grayscale-fast-80x160-typer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast80x160Typer},
}

// buildGrayscaleFast80x160Typer builds the grayscale-fast-80x160-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast80x160Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160SmoothStyle = def{
	name: "grayscale-fast-80x160-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.GrayscaleFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast80x160Smooth},
}

// buildGrayscaleFast80x160Smooth builds the grayscale-fast-80x160-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast80x160Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	name: "color-fast-80x160",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast80x160(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160TyperStyle = def{
	name: "color-fast-80x160-typer",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast80x160Typer},
}

// buildColorFast80x160Typer builds the color-fast-80x160-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast80x160Typer(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160SmoothStyle = def{
	name: "color-fast-80x160-smooth",
	reqs: style.SurfaceRequirements{MinWidth: 80, MinHeight: 160, Capability: style.ColorFast, MinRows: 1, MinCharsPerLine: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast80x160Smooth},
}

// buildColorFast80x160Smooth builds the color-fast-80x160-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast80x160Smooth(snap source.PagerSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, pol, ctx, d)
	// Per-style additions go here.
	return vd
}
