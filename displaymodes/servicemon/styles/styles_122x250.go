package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds the mono-slow-122x250 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoFast122x250},
}

// buildMonoFast122x250 builds the mono-fast-122x250 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds the grayscale-slow-122x250 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleFast122x250},
}

// buildGrayscaleFast122x250 builds the grayscale-fast-122x250 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds the color-slow-122x250 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildColorFast122x250},
}

// buildColorFast122x250 builds the color-fast-122x250 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast122x250(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
