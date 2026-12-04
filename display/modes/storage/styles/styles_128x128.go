package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x128 panels (square).

var MonoFast128x128Style = def{
	name: "mono-fast-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128},
}

func buildMonoFast128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x128BarsStyle = def{
	name: "mono-fast-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Bars},
}

func buildMonoFast128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x128FocusStyle = def{
	name: "mono-fast-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x128Focus, UsesRates: true},
}

func buildMonoFast128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow128x128Style = def{
	name: "mono-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128},
}

func buildMonoSlow128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x128BarsStyle = def{
	name: "mono-slow-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Bars},
}

func buildMonoSlow128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x128FocusStyle = def{
	name: "mono-slow-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x128Focus, UsesRates: true},
}

func buildMonoSlow128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128Style = def{
	name: "grayscale-fast-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128},
}

func buildGrayscaleFast128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128BarsStyle = def{
	name: "grayscale-fast-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Bars},
}

func buildGrayscaleFast128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x128FocusStyle = def{
	name: "grayscale-fast-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x128Focus, UsesRates: true},
}

func buildGrayscaleFast128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128Style = def{
	name: "grayscale-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128},
}

func buildGrayscaleSlow128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128BarsStyle = def{
	name: "grayscale-slow-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Bars},
}

func buildGrayscaleSlow128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x128FocusStyle = def{
	name: "grayscale-slow-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x128Focus, UsesRates: true},
}

func buildGrayscaleSlow128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast128x128Style = def{
	name: "color-fast-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128},
}

func buildColorFast128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x128BarsStyle = def{
	name: "color-fast-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Bars},
}

func buildColorFast128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x128FocusStyle = def{
	name: "color-fast-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x128Focus, UsesRates: true},
}

func buildColorFast128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow128x128Style = def{
	name: "color-slow-128x128",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128},
}

func buildColorSlow128x128(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x128BarsStyle = def{
	name: "color-slow-128x128-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Bars},
}

func buildColorSlow128x128Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x128FocusStyle = def{
	name: "color-slow-128x128-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 128, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x128Focus, UsesRates: true},
}

func buildColorSlow128x128Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
