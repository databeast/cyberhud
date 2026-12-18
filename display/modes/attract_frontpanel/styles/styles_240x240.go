package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// Front Panel style declarations for 240x240 panels.

var MonoSlow240x240Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	Params: kit.Params{BuildFn: buildMonoSlow240x240},
})

// buildMonoSlow240x240 builds the mono-slow-240x240 style, 240x240, for
// a 1-bit e-paper panel with slow refresh: the poster frame, white-only, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoSlow240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var MonoFast240x240Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.MonoFast, W: 240, H: 240},
	Params: kit.Params{BuildFn: buildMonoFast240x240},
})

// buildMonoFast240x240 builds the mono-fast-240x240 style, 240x240, for
// a 1-bit panel with fast refresh (OLED): full animation, white-only, dithered fades.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildMonoFast240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x240Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	Params: kit.Params{BuildFn: buildGrayscaleSlow240x240},
})

// buildGrayscaleSlow240x240 builds the grayscale-slow-240x240 style, 240x240, for
// a grayscale e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleSlow240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	Params: kit.Params{BuildFn: buildGrayscaleFast240x240},
})

// buildGrayscaleFast240x240 builds the grayscale-fast-240x240 style, 240x240, for
// a grayscale panel with fast refresh: full animation, glow and scanlines in gray.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildGrayscaleFast240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x240Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	Params: kit.Params{BuildFn: buildColorSlow240x240},
})

// buildColorSlow240x240 builds the color-slow-240x240 style, 240x240, for
// a color e-paper panel with slow refresh: the poster frame, no animation.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorSlow240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240Style = Set.Add(kit.Def{
	Panel:   style.ID{Cap: style.ColorFast, W: 240, H: 240},
	Params:  kit.Params{BuildFn: buildColorFast240x240},
	Default: true,
})

// buildColorFast240x240 builds the color-fast-240x240 style, 240x240, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast240x240(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
