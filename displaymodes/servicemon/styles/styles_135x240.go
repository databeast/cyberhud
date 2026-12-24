package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 135x240 panels.

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoSlow135x240},
}

// buildMonoSlow135x240 builds the mono-slow-135x240 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoFast135x240},
}

// buildMonoFast135x240 builds the mono-fast-135x240 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow135x240},
}

// buildGrayscaleSlow135x240 builds the grayscale-slow-135x240 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast135x240},
}

// buildGrayscaleFast135x240 builds the grayscale-fast-135x240 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildColorSlow135x240},
}

// buildColorSlow135x240 builds the color-slow-135x240 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorFast135x240},
}

// buildColorFast135x240 builds the color-fast-135x240 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast135x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
