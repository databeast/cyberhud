package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/users/source"
)

// Users style declarations for 128x128 panels.

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoSlow128x128},
}

// buildMonoSlow128x128 builds the mono-slow-128x128 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast128x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds the mono-fast-128x128 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow128x128},
}

// buildGrayscaleSlow128x128 builds the grayscale-slow-128x128 style: the
// settled list, local sessions in gray. It runs the shared engine.
func buildGrayscaleSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds the grayscale-fast-128x128 style: full
// animation, local sessions in gray. It runs the shared engine.
func buildGrayscaleFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildColorSlow128x128},
}

// buildColorSlow128x128 builds the color-slow-128x128 style: the settled list,
// local sessions in gray. It runs the shared engine.
func buildColorSlow128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds the color-fast-128x128 style: full animation,
// logins in green and logouts in red. It runs the shared engine.
func buildColorFast128x128(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
