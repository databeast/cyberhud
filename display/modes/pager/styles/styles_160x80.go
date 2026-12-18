package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 160x80 panels.

var GrayscaleFast160x80Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds the grayscale-fast-160x80 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast160x80(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80TyperStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast160x80Typer},
}

// buildGrayscaleFast160x80Typer builds the grayscale-fast-160x80-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast160x80Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80SmoothStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast160x80Smooth},
}

// buildGrayscaleFast160x80Smooth builds the grayscale-fast-160x80-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast160x80Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 160, H: 80},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds the color-fast-160x80 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast160x80(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80TyperStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast160x80Typer},
}

// buildColorFast160x80Typer builds the color-fast-160x80-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast160x80Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80SmoothStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast160x80Smooth},
}

// buildColorFast160x80Smooth builds the color-fast-160x80-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast160x80Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
