package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/users/source"
)

// Users style declarations for 480x320 panels.

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoSlow480x320},
}

// buildMonoSlow480x320 builds the mono-slow-480x320 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoFast480x320},
}

// buildMonoFast480x320 builds the mono-fast-480x320 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow480x320},
}

// buildGrayscaleSlow480x320 builds the grayscale-slow-480x320 style: the
// settled list, local sessions in gray. It runs the shared engine.
func buildGrayscaleSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds the grayscale-fast-480x320 style: full
// animation, local sessions in gray. It runs the shared engine.
func buildGrayscaleFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildColorSlow480x320},
}

// buildColorSlow480x320 builds the color-slow-480x320 style: the settled list,
// local sessions in gray. It runs the shared engine.
func buildColorSlow480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds the color-fast-480x320 style: full animation,
// logins in green and logouts in red. It runs the shared engine.
func buildColorFast480x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
