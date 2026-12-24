package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 80x160 panels.

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

// buildMonoSlow80x160 builds the mono-slow-80x160 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoFast80x160},
}

// buildMonoFast80x160 builds the mono-fast-80x160 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

// buildGrayscaleSlow80x160 builds the grayscale-slow-80x160 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds the grayscale-fast-80x160 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

// buildColorSlow80x160 builds the color-slow-80x160 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds the color-fast-80x160 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast80x160(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
