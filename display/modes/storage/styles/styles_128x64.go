package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x64 panels (landscape).

var MonoFast128x64Style = def{
	name: "mono-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64},
}

func buildMonoFast128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x64BarsStyle = def{
	name: "mono-fast-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Bars},
}

func buildMonoFast128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x64FocusStyle = def{
	name: "mono-fast-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x64Focus, UsesRates: true},
}

func buildMonoFast128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow128x64Style = def{
	name: "mono-slow-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64},
}

func buildMonoSlow128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x64BarsStyle = def{
	name: "mono-slow-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Bars},
}

func buildMonoSlow128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x64FocusStyle = def{
	name: "mono-slow-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x64Focus, UsesRates: true},
}

func buildMonoSlow128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x64Style = def{
	name: "grayscale-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x64},
}

func buildGrayscaleFast128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x64BarsStyle = def{
	name: "grayscale-fast-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x64Bars},
}

func buildGrayscaleFast128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x64FocusStyle = def{
	name: "grayscale-fast-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x64Focus, UsesRates: true},
}

func buildGrayscaleFast128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64Style = def{
	name: "grayscale-slow-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64},
}

func buildGrayscaleSlow128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64BarsStyle = def{
	name: "grayscale-slow-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Bars},
}

func buildGrayscaleSlow128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x64FocusStyle = def{
	name: "grayscale-slow-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x64Focus, UsesRates: true},
}

func buildGrayscaleSlow128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast128x64Style = def{
	name: "color-fast-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x64},
}

func buildColorFast128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x64BarsStyle = def{
	name: "color-fast-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x64Bars},
}

func buildColorFast128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x64FocusStyle = def{
	name: "color-fast-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x64Focus, UsesRates: true},
}

func buildColorFast128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow128x64Style = def{
	name: "color-slow-128x64",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64},
}

func buildColorSlow128x64(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x64BarsStyle = def{
	name: "color-slow-128x64-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Bars},
}

func buildColorSlow128x64Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x64FocusStyle = def{
	name: "color-slow-128x64-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 64, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x64Focus, UsesRates: true},
}

func buildColorSlow128x64Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
