package displaymode

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/greeble"
)

// Template style declarations for 800x480 panels.

// MonoSlow800x480Style targets a 1-bit e-paper panel with slow refresh, 800x480.
var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds mono-slow-800x480 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow800x480(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast800x480Style targets a grayscale panel with fast refresh, 800x480.
var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds grayscale-fast-800x480 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast800x480(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast800x480Style targets a color panel with fast refresh (TFT), 800x480.
var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds color-fast-800x480: the shared engine first, then this panel's own
// addition. A large panel has room to frame its content, so it adds corner
// brackets from the shared greeble widgets on top of the engine's view.
func buildColorFast800x480(snap Snapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, ctx, d.p)
	h := ctx.Hints()
	if b := greeble.Brackets(greeble.BracketsConfig{
		Bounds:    image.Rect(0, 0, h.PixelWidth, h.PixelHeight),
		Inset:     8,
		Thickness: 2,
		Color:     color.RGBA{0xFF, 0xB0, 0x00, 0xFF},
	}, ctx.FrameTime()); b != nil {
		vd.Sprites = append(vd.Sprites, *b)
	}
	return vd
}
