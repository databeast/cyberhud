package styles

import (
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/style"
)

// Pager style declarations for 64x128 panels.

var MonoFast64x128Style = def{
	id:   style.ID{Cap: style.MonoFast, W: 64, H: 128},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds the mono-fast-64x128 style for
// a 1-bit panel with fast refresh (OLED): line scroll on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast64x128(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128TyperStyle = def{
	id:   style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "typer"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentTyper, BuildFn: buildMonoFast64x128Typer},
}

// buildMonoFast64x128Typer builds the mono-fast-64x128-typer sub-style for
// a 1-bit panel with fast refresh (OLED): text revealed character by character, left-aligned, on the row plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast64x128Typer(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128SmoothStyle = def{
	id:   style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "smooth"},
	need: style.TextNeed{Rows: 1, Chars: 1},
	p:    Params{Presentation: source.PresentSmooth, BuildFn: buildMonoFast64x128Smooth},
}

// buildMonoFast64x128Smooth builds the mono-fast-64x128-smooth sub-style for
// a 1-bit panel with fast refresh (OLED): sub-pixel scrolling with eased speed changes and faded top and
// bottom edges, on the sprite plane.
//
// It runs the shared placement (coreBuild) and returns the result. Add calls
// after it to change this panel alone, or replace it with custom layout code.
func buildMonoFast64x128Smooth(snap source.PagerSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := coreBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
