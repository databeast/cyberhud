package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 480x320 panels.

var MonoSlow480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildMonoSlow480x320},
})

// buildMonoSlow480x320 builds the mono-slow-480x320 style, 480x320, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildMonoFast480x320},
})

// buildMonoFast480x320 builds the mono-fast-480x320 style, 480x320, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildGrayscaleSlow480x320},
})

// buildGrayscaleSlow480x320 builds the grayscale-slow-480x320 style, 480x320, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildGrayscaleFast480x320},
})

// buildGrayscaleFast480x320 builds the grayscale-fast-480x320 style, 480x320, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildColorSlow480x320},
})

// buildColorSlow480x320 builds the color-slow-480x320 style, 480x320, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 480, H: 320},
	Params: kit.Params{BuildFn: buildColorFast480x320},
})

// buildColorFast480x320 builds the color-fast-480x320 style, 480x320, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast480x320(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
