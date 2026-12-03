package displaymode

import (
	"image"
	"image/color"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/greeble"
)

// Template style declarations: one def and one build function per panel.
//
// This file is the pattern to copy. Each panel's def names its own build
// function, and that pair is the unit of change: editing one panel touches its
// def and function and nothing else. A build function can
//
//   - call the shared engine and return its view (almost every panel here),
//   - call the engine and then add its own calls (buildColorFast800x480),
//   - or ignore the shared code and lay the panel out from scratch
//     (buildColorFast240x240Graphics, in style_graphics_example.go).
//
// The engine can also be tuned per panel through Params (see
// buildMonoFast128x32's def, which caps the font size) without writing code.
//
// Naming: a def is "<capability>-<W>x<H>"; its function is the same name in
// camel case with a "build" prefix. Style names are user-visible (policy,
// panel aliases), so never rename one.

// MonoFast128x32Style targets a 1-bit panel with fast refresh (OLED), 128x32.
var MonoFast128x32Style = def{
	name: "mono-fast-128x32",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 32, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x32, MaxTier: tiercatalog.TierNormal},
}

// buildMonoFast128x32 builds mono-fast-128x32 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoFast128x32(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoFast128x64Style targets a 1-bit panel with fast refresh (OLED), 128x64.
var MonoFast128x64Style = def{
	name: "mono-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds mono-fast-128x64 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoFast128x64(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast160x80Style targets a color panel with fast refresh (TFT), 160x80.
var ColorFast160x80Style = def{
	name: "color-fast-160x80",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds color-fast-160x80 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast160x80(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast160x128Style targets a color panel with fast refresh (TFT), 160x128.
var ColorFast160x128Style = def{
	name: "color-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds color-fast-160x128 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast160x128(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast240x135Style targets a color panel with fast refresh (TFT), 240x135.
var ColorFast240x135Style = def{
	name: "color-fast-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds color-fast-240x135 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast240x135(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast240x240Style targets a color panel with fast refresh (TFT), 240x240.
var ColorFast240x240Style = def{
	name: "color-fast-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast240x240},
}

// buildColorFast240x240 builds color-fast-240x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast240x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast320x240Style targets a color panel with fast refresh (TFT), 320x240.
var ColorFast320x240Style = def{
	name: "color-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds color-fast-320x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast320x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast480x320Style targets a color panel with fast refresh (TFT), 480x320.
var ColorFast480x320Style = def{
	name: "color-fast-480x320",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds color-fast-480x320 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildColorFast480x320(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// ColorFast800x480Style targets a color panel with fast refresh (TFT), 800x480.
var ColorFast800x480Style = def{
	name: "color-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds color-fast-800x480: the shared engine first, then this panel's own
// addition. A large panel has room to frame its content, so it adds corner
// brackets from the shared greeble widgets on top of the engine's view.
func buildColorFast800x480(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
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

// MonoSlow122x250Style targets a 1-bit e-paper panel with slow refresh, 122x250.
var MonoSlow122x250Style = def{
	name: "mono-slow-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds mono-slow-122x250 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow122x250(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow176x264Style targets a 1-bit e-paper panel with slow refresh, 176x264.
var MonoSlow176x264Style = def{
	name: "mono-slow-176x264",
	reqs: style.SurfaceRequirements{MinWidth: 176, MinHeight: 264, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds mono-slow-176x264 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow176x264(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow200x200Style targets a 1-bit e-paper panel with slow refresh, 200x200.
var MonoSlow200x200Style = def{
	name: "mono-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds mono-slow-200x200 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow200x200(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow212x104Style targets a 1-bit e-paper panel with slow refresh, 212x104.
var MonoSlow212x104Style = def{
	name: "mono-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds mono-slow-212x104 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow212x104(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow296x128Style targets a 1-bit e-paper panel with slow refresh, 296x128.
var MonoSlow296x128Style = def{
	name: "mono-slow-296x128",
	reqs: style.SurfaceRequirements{MinWidth: 296, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds mono-slow-296x128 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow296x128(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow400x300Style targets a 1-bit e-paper panel with slow refresh, 400x300.
var MonoSlow400x300Style = def{
	name: "mono-slow-400x300",
	reqs: style.SurfaceRequirements{MinWidth: 400, MinHeight: 300, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow400x300},
}

// buildMonoSlow400x300 builds mono-slow-400x300 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow400x300(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow480x800Style targets a 1-bit e-paper panel with slow refresh, 480x800.
var MonoSlow480x800Style = def{
	name: "mono-slow-480x800",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 800, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds mono-slow-480x800 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow480x800(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// MonoSlow800x480Style targets a 1-bit e-paper panel with slow refresh, 800x480.
var MonoSlow800x480Style = def{
	name: "mono-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds mono-slow-800x480 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildMonoSlow800x480(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast160x80Style targets a grayscale panel with fast refresh, 160x80.
var GrayscaleFast160x80Style = def{
	name: "grayscale-fast-160x80",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 80, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds grayscale-fast-160x80 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast160x80(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast160x128Style targets a grayscale panel with fast refresh, 160x128.
var GrayscaleFast160x128Style = def{
	name: "grayscale-fast-160x128",
	reqs: style.SurfaceRequirements{MinWidth: 160, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds grayscale-fast-160x128 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast160x128(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast240x135Style targets a grayscale panel with fast refresh, 240x135.
var GrayscaleFast240x135Style = def{
	name: "grayscale-fast-240x135",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 135, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds grayscale-fast-240x135 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast240x135(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast240x240Style targets a grayscale panel with fast refresh, 240x240.
var GrayscaleFast240x240Style = def{
	name: "grayscale-fast-240x240",
	reqs: style.SurfaceRequirements{MinWidth: 240, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast240x240},
}

// buildGrayscaleFast240x240 builds grayscale-fast-240x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast240x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast320x240Style targets a grayscale panel with fast refresh, 320x240.
var GrayscaleFast320x240Style = def{
	name: "grayscale-fast-320x240",
	reqs: style.SurfaceRequirements{MinWidth: 320, MinHeight: 240, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds grayscale-fast-320x240 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast320x240(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast480x320Style targets a grayscale panel with fast refresh, 480x320.
var GrayscaleFast480x320Style = def{
	name: "grayscale-fast-480x320",
	reqs: style.SurfaceRequirements{MinWidth: 480, MinHeight: 320, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds grayscale-fast-480x320 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast480x320(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}

// GrayscaleFast800x480Style targets a grayscale panel with fast refresh, 800x480.
var GrayscaleFast800x480Style = def{
	name: "grayscale-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds grayscale-fast-800x480 with the shared engine. Add calls after the
// engine to change this panel alone, or replace the call with your own layout.
func buildGrayscaleFast800x480(snap Snapshot, pol Policy, ctx style.StyleContext, d def) style.ViewData {
	vd := templateBuild(snap, pol, ctx, d.p)
	// Per-style additions go here.
	return vd
}
