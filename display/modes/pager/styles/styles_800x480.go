package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds the mono-slow-800x480 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow800x480(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds the grayscale-slow-800x480 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow800x480(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds the grayscale-fast-800x480 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast800x480(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480TyperStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast800x480Typer},
}

// buildGrayscaleFast800x480Typer builds the grayscale-fast-800x480-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast800x480Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480SmoothStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast800x480Smooth},
}

// buildGrayscaleFast800x480Smooth builds the grayscale-fast-800x480-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast800x480Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds the color-slow-800x480 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow800x480(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 800, H: 480},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds the color-fast-800x480 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast800x480(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480TyperStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast800x480Typer},
}

// buildColorFast800x480Typer builds the color-fast-800x480-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast800x480Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480SmoothStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast800x480Smooth},
}

// buildColorFast800x480Smooth builds the color-fast-800x480-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast800x480Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
