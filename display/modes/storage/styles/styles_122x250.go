package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 122x250 panels (portrait).

var MonoFast122x250Style = def{
	name: "mono-fast-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast122x250},
}

func buildMonoFast122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast122x250BarsStyle = def{
	name: "mono-fast-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast122x250Bars},
}

func buildMonoFast122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast122x250FocusStyle = def{
	name: "mono-fast-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast122x250Focus, UsesRates: true},
}

func buildMonoFast122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow122x250Style = def{
	name: "mono-slow-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250},
}

func buildMonoSlow122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow122x250BarsStyle = def{
	name: "mono-slow-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250Bars},
}

func buildMonoSlow122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow122x250FocusStyle = def{
	name: "mono-slow-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow122x250Focus, UsesRates: true},
}

func buildMonoSlow122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast122x250Style = def{
	name: "grayscale-fast-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast122x250},
}

func buildGrayscaleFast122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast122x250BarsStyle = def{
	name: "grayscale-fast-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast122x250Bars},
}

func buildGrayscaleFast122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast122x250FocusStyle = def{
	name: "grayscale-fast-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast122x250Focus, UsesRates: true},
}

func buildGrayscaleFast122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250Style = def{
	name: "grayscale-slow-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250},
}

func buildGrayscaleSlow122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250BarsStyle = def{
	name: "grayscale-slow-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Bars},
}

func buildGrayscaleSlow122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow122x250FocusStyle = def{
	name: "grayscale-slow-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow122x250Focus, UsesRates: true},
}

func buildGrayscaleSlow122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast122x250Style = def{
	name: "color-fast-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast122x250},
}

func buildColorFast122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast122x250BarsStyle = def{
	name: "color-fast-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast122x250Bars},
}

func buildColorFast122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast122x250FocusStyle = def{
	name: "color-fast-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast122x250Focus, UsesRates: true},
}

func buildColorFast122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow122x250Style = def{
	name: "color-slow-122x250",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250},
}

func buildColorSlow122x250(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow122x250BarsStyle = def{
	name: "color-slow-122x250-bars",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Bars},
}

func buildColorSlow122x250Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow122x250FocusStyle = def{
	name: "color-slow-122x250-focus",
	reqs: style.SurfaceRequirements{MinWidth: 122, MinHeight: 250, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow122x250Focus, UsesRates: true},
}

func buildColorSlow122x250Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
