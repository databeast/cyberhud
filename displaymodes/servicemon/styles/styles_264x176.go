package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// Servicemon style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds the mono-slow-264x176 style: the settled list,
// white only, no animation. It runs the shared engine; add calls after it to
// change this panel alone, or replace it with a layout of its own.
func buildMonoSlow264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoFast264x176},
}

// buildMonoFast264x176 builds the mono-fast-264x176 style: full animation,
// white only, fades dithered. It runs the shared engine.
func buildMonoFast264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds the grayscale-slow-264x176 style: the
// settled list, a port that is up a filled LED and one that is down a ring.
// It runs the shared engine.
func buildGrayscaleSlow264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleFast264x176},
}

// buildGrayscaleFast264x176 builds the grayscale-fast-264x176 style: full
// animation, a port that is up a filled LED and one that is down a ring. It
// runs the shared engine.
func buildGrayscaleFast264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds the color-slow-264x176 style: the settled list,
// ports that are up in green and ports that are down in red. It runs the shared
// engine.
func buildColorSlow264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{BuildFn: buildColorFast264x176},
}

// buildColorFast264x176 builds the color-fast-264x176 style: full animation,
// ports that are up in green and ports that are down in red, a change of state
// flashing and sweeping. It runs the shared engine.
func buildColorFast264x176(v source.View, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(v, ctx, d.p)
	// Per-style additions go here.
	return vd
}
