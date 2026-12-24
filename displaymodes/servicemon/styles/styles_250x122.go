package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoSlow250x122},
}

// buildMonoSlow250x122 builds the mono-slow-250x122 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoFast250x122},
}

// buildMonoFast250x122 builds the mono-fast-250x122 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

// buildGrayscaleSlow250x122 builds the grayscale-slow-250x122 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleFast250x122},
}

// buildGrayscaleFast250x122 builds the grayscale-fast-250x122 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

// buildColorSlow250x122 builds the color-slow-250x122 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{BuildFn: buildColorFast250x122},
}

// buildColorFast250x122 builds the color-fast-250x122 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast250x122(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
