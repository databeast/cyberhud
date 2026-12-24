package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 480x800 panels.

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds the mono-slow-480x800 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoFast480x800},
}

// buildMonoFast480x800 builds the mono-fast-480x800 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleSlow480x800},
}

// buildGrayscaleSlow480x800 builds the grayscale-slow-480x800 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast480x800},
}

// buildGrayscaleFast480x800 builds the grayscale-fast-480x800 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildColorSlow480x800},
}

// buildColorSlow480x800 builds the color-slow-480x800 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorFast480x800},
}

// buildColorFast480x800 builds the color-fast-480x800 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast480x800(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
