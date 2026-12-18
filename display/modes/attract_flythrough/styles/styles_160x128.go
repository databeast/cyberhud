package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Fly-Through style declarations for 160x128 panels.

var MonoSlow160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildMonoSlow160x128},
})

// buildMonoSlow160x128 builds the mono-slow-160x128 style, 160x128, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildMonoFast160x128},
})

// buildMonoFast160x128 builds the mono-fast-160x128 style, 160x128, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildGrayscaleSlow160x128},
})

// buildGrayscaleSlow160x128 builds the grayscale-slow-160x128 style, 160x128, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildGrayscaleFast160x128},
})

// buildGrayscaleFast160x128 builds the grayscale-fast-160x128 style, 160x128, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildColorSlow160x128},
})

// buildColorSlow160x128 builds the color-slow-160x128 style, 160x128, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 160, H: 128},
	Params: kit.Params{BuildFn: buildColorFast160x128},
})

// buildColorFast160x128 builds the color-fast-160x128 style, 160x128, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast160x128(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
