package styles

import (
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
)

// ICE Breaker style declarations for 13x9 panels.

var ColorFast13x9Style = Set.Add(kit.Def{
	Panel:  style.ID{Cap: style.ColorFast, W: 13, H: 9},
	Params: kit.Params{BuildFn: buildColorFast13x9},
})

// buildColorFast13x9 builds the color-fast-13x9 style, 13x9, for
// a color panel with fast refresh (TFT or color OLED): every effect.
//
// It runs the shared engine with this style's Params and returns the result.
// Add calls after the engine to change this panel alone, or replace the
// engine call with custom layout code; see the Def docs in attractkit for examples.
func buildColorFast13x9(v kit.View, ctx style.StyleContext, d kit.Def) style.ViewData {
	vd := kit.StageBuild(v, ctx, d.Params)
	// Per-style additions go here.
	return vd
}
