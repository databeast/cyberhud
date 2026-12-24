package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 160x80 panels.

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoSlow160x80},
}

// buildMonoSlow160x80 builds the mono-slow-160x80 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoFast160x80},
}

// buildMonoFast160x80 builds the mono-fast-160x80 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleSlow160x80},
}

// buildGrayscaleSlow160x80 builds the grayscale-slow-160x80 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds the grayscale-fast-160x80 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildColorSlow160x80},
}

// buildColorSlow160x80 builds the color-slow-160x80 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds the color-fast-160x80 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast160x80(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
