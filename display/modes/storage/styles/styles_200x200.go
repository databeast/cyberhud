package styles

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 200x200 panels (square).

var MonoFast200x200Style = def{
	name: "mono-fast-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast200x200},
}

func buildMonoFast200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast200x200BarsStyle = def{
	name: "mono-fast-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast200x200Bars},
}

func buildMonoFast200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoFast200x200FocusStyle = def{
	name: "mono-fast-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoFast},
	p:    Params{BuildFn: buildMonoFast200x200Focus, UsesRates: true},
}

func buildMonoFast200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var MonoSlow200x200Style = def{
	name: "mono-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200},
}

func buildMonoSlow200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow200x200BarsStyle = def{
	name: "mono-slow-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200Bars},
}

func buildMonoSlow200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var MonoSlow200x200FocusStyle = def{
	name: "mono-slow-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.MonoSlow},
	p:    Params{BuildFn: buildMonoSlow200x200Focus, UsesRates: true},
}

func buildMonoSlow200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleFast200x200Style = def{
	name: "grayscale-fast-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast200x200},
}

func buildGrayscaleFast200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast200x200BarsStyle = def{
	name: "grayscale-fast-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast200x200Bars},
}

func buildGrayscaleFast200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleFast200x200FocusStyle = def{
	name: "grayscale-fast-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleFast},
	p:    Params{BuildFn: buildGrayscaleFast200x200Focus, UsesRates: true},
}

func buildGrayscaleFast200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200Style = def{
	name: "grayscale-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200},
}

func buildGrayscaleSlow200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200BarsStyle = def{
	name: "grayscale-slow-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Bars},
}

func buildGrayscaleSlow200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var GrayscaleSlow200x200FocusStyle = def{
	name: "grayscale-slow-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildGrayscaleSlow200x200Focus, UsesRates: true},
}

func buildGrayscaleSlow200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorFast200x200Style = def{
	name: "color-fast-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast200x200},
}

func buildColorFast200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast200x200BarsStyle = def{
	name: "color-fast-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast200x200Bars},
}

func buildColorFast200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorFast200x200FocusStyle = def{
	name: "color-fast-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorFast},
	p:    Params{BuildFn: buildColorFast200x200Focus, UsesRates: true},
}

func buildColorFast200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}

var ColorSlow200x200Style = def{
	name: "color-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200},
}

func buildColorSlow200x200(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow200x200BarsStyle = def{
	name: "color-slow-200x200-bars",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Bars},
}

func buildColorSlow200x200Bars(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(snap, pol, ctx, d)
}

var ColorSlow200x200FocusStyle = def{
	name: "color-slow-200x200-focus",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildColorSlow200x200Focus, UsesRates: true},
}

func buildColorSlow200x200Focus(snap source.StorageSnapshot, pol source.Policy, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(snap, pol, ctx, d)
}
