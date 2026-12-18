package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 480x800 panels.

var MonoSlow480x800Style = def{
	id:   style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds the mono-slow-480x800 style for
// a 1-bit e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoSlow480x800(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x800Style = def{
	id:   style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleSlow480x800},
}

// buildGrayscaleSlow480x800 builds the grayscale-slow-480x800 style for
// a grayscale e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleSlow480x800(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800Style = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildGrayscaleFast480x800},
}

// buildGrayscaleFast480x800 builds the grayscale-fast-480x800 style for
// a grayscale panel with fast refresh: line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast480x800(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800TyperStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildGrayscaleFast480x800Typer},
}

// buildGrayscaleFast480x800Typer builds the grayscale-fast-480x800-typer sub-style for
// a grayscale panel with fast refresh: text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast480x800Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800SmoothStyle = def{
	id:   style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildGrayscaleFast480x800Smooth},
}

// buildGrayscaleFast480x800Smooth builds the grayscale-fast-480x800-smooth sub-style for
// a grayscale panel with fast refresh: sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildGrayscaleFast480x800Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x800Style = def{
	id:   style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorSlow480x800},
}

// buildColorSlow480x800 builds the color-slow-480x800 style for
// a color e-paper panel with slow refresh: page transitions on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorSlow480x800(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800Style = def{
	id:   style.ID{Cap: style.ColorFast, W: 480, H: 800},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildColorFast480x800},
}

// buildColorFast480x800 builds the color-fast-480x800 style for
// a color panel with fast refresh (TFT or LED matrix): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast480x800(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800TyperStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildColorFast480x800Typer},
}

// buildColorFast480x800Typer builds the color-fast-480x800-typer sub-style for
// a color panel with fast refresh (TFT or LED matrix): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast480x800Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800SmoothStyle = def{
	id:   style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildColorFast480x800Smooth},
}

// buildColorFast480x800Smooth builds the color-fast-480x800-smooth sub-style for
// a color panel with fast refresh (TFT or LED matrix): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildColorFast480x800Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
