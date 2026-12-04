package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 128x296 panels (portrait).

var MonoFast128x296Style = def{
	name: "mono-fast-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x296},
}

func buildMonoFast128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x296BarsStyle = def{
	name: "mono-fast-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x296Bars},
}

func buildMonoFast128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast128x296FocusStyle = def{
	name: "mono-fast-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast128x296Focus, UsesRates: true},
}

func buildMonoFast128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow128x296Style = def{
	name: "mono-slow-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x296},
}

func buildMonoSlow128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x296BarsStyle = def{
	name: "mono-slow-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x296Bars},
}

func buildMonoSlow128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow128x296FocusStyle = def{
	name: "mono-slow-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow128x296Focus, UsesRates: true},
}

func buildMonoSlow128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x296Style = def{
	name: "grayscale-fast-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x296},
}

func buildGrayscaleFast128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x296BarsStyle = def{
	name: "grayscale-fast-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x296Bars},
}

func buildGrayscaleFast128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast128x296FocusStyle = def{
	name: "grayscale-fast-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast128x296Focus, UsesRates: true},
}

func buildGrayscaleFast128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296Style = def{
	name: "grayscale-slow-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296},
}

func buildGrayscaleSlow128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296BarsStyle = def{
	name: "grayscale-slow-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Bars},
}

func buildGrayscaleSlow128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow128x296FocusStyle = def{
	name: "grayscale-slow-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow128x296Focus, UsesRates: true},
}

func buildGrayscaleSlow128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast128x296Style = def{
	name: "color-fast-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x296},
}

func buildColorFast128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x296BarsStyle = def{
	name: "color-fast-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x296Bars},
}

func buildColorFast128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast128x296FocusStyle = def{
	name: "color-fast-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast128x296Focus, UsesRates: true},
}

func buildColorFast128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow128x296Style = def{
	name: "color-slow-128x296",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296},
}

func buildColorSlow128x296(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x296BarsStyle = def{
	name: "color-slow-128x296-bars",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Bars},
}

func buildColorSlow128x296Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow128x296FocusStyle = def{
	name: "color-slow-128x296-focus",
	reqs: style.SurfaceRequirements{MinWidth: 128, MinHeight: 296, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow128x296Focus, UsesRates: true},
}

func buildColorSlow128x296Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
