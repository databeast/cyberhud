package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 212x104 panels.

var MonoSlow212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildMonoSlow212x104},
})

// buildMonoSlow212x104 builds the mono-slow-212x104 style, 212x104, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildMonoFast212x104},
})

// buildMonoFast212x104 builds the mono-fast-212x104 style, 212x104, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildGrayscaleSlow212x104},
})

// buildGrayscaleSlow212x104 builds the grayscale-slow-212x104 style, 212x104, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildGrayscaleFast212x104},
})

// buildGrayscaleFast212x104 builds the grayscale-fast-212x104 style, 212x104, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildColorSlow212x104},
})

// buildColorSlow212x104 builds the color-slow-212x104 style, 212x104, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 212, H: 104},
	Params: kit.Params{BuildFn: buildColorFast212x104},
})

// buildColorFast212x104 builds the color-fast-212x104 style, 212x104, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast212x104(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
