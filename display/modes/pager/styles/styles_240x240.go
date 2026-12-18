package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 240x240 panels.

var GrayscaleFast240x240Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleFast240x240},
}

// buildGrayscaleFast240x240 builds the grayscale-fast-240x240 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast240x240(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240TyperStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast240x240Typer},
}

// buildGrayscaleFast240x240Typer builds the grayscale-fast-240x240-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast240x240Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240SmoothStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast240x240Smooth},
}

// buildGrayscaleFast240x240Smooth builds the grayscale-fast-240x240-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast240x240Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 240, H: 240},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorFast240x240},
}

// buildColorFast240x240 builds the color-fast-240x240 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast240x240(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240TyperStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast240x240Typer},
}

// buildColorFast240x240Typer builds the color-fast-240x240-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast240x240Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240SmoothStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast240x240Smooth},
}

// buildColorFast240x240Smooth builds the color-fast-240x240-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast240x240Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
