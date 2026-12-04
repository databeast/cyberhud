package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 800x480 panels (landscape).

var MonoFast800x480Style = def{
	name: "mono-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast800x480},
}

func buildMonoFast800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast800x480BarsStyle = def{
	name: "mono-fast-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast800x480Bars},
}

func buildMonoFast800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast800x480FocusStyle = def{
	name: "mono-fast-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast800x480Focus, UsesRates: true},
}

func buildMonoFast800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow800x480Style = def{
	name: "mono-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480},
}

func buildMonoSlow800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow800x480BarsStyle = def{
	name: "mono-slow-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Bars},
}

func buildMonoSlow800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow800x480FocusStyle = def{
	name: "mono-slow-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow800x480Focus, UsesRates: true},
}

func buildMonoSlow800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480Style = def{
	name: "grayscale-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480},
}

func buildGrayscaleFast800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480BarsStyle = def{
	name: "grayscale-fast-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Bars},
}

func buildGrayscaleFast800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast800x480FocusStyle = def{
	name: "grayscale-fast-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast800x480Focus, UsesRates: true},
}

func buildGrayscaleFast800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480Style = def{
	name: "grayscale-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480},
}

func buildGrayscaleSlow800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480BarsStyle = def{
	name: "grayscale-slow-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Bars},
}

func buildGrayscaleSlow800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow800x480FocusStyle = def{
	name: "grayscale-slow-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow800x480Focus, UsesRates: true},
}

func buildGrayscaleSlow800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast800x480Style = def{
	name: "color-fast-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480},
}

func buildColorFast800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast800x480BarsStyle = def{
	name: "color-fast-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Bars},
}

func buildColorFast800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast800x480FocusStyle = def{
	name: "color-fast-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast800x480Focus, UsesRates: true},
}

func buildColorFast800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow800x480Style = def{
	name: "color-slow-800x480",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480},
}

func buildColorSlow800x480(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow800x480BarsStyle = def{
	name: "color-slow-800x480-bars",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Bars},
}

func buildColorSlow800x480Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow800x480FocusStyle = def{
	name: "color-slow-800x480-focus",
	reqs: style.SurfaceRequirements{MinWidth: 800, MinHeight: 480, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow800x480Focus, UsesRates: true},
}

func buildColorSlow800x480Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
