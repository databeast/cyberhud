package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 240x320 panels.

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoSlow240x320},
}

// buildMonoSlow240x320 builds the mono-slow-240x320 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoFast240x320},
}

// buildMonoFast240x320 builds the mono-fast-240x320 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow240x320},
}

// buildGrayscaleSlow240x320 builds the grayscale-slow-240x320 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x320},
}

// buildGrayscaleFast240x320 builds the grayscale-fast-240x320 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildColorSlow240x320},
}

// buildColorSlow240x320 builds the color-slow-240x320 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

// buildColorFast240x320 builds the color-fast-240x320 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast240x320(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
