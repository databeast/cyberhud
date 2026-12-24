package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 122x250 panels.

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

// buildMonoSlow122x250 builds mono-slow-122x250: the entry list on a 1-bit slow panel.
func buildMonoSlow122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoFast122x250},
}

// buildMonoFast122x250 builds mono-fast-122x250: the entry list on a 1-bit fast panel.
func buildMonoFast122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleSlow122x250},
}

// buildGrayscaleSlow122x250 builds grayscale-slow-122x250: the entry list on a grayscale slow panel.
func buildGrayscaleSlow122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildGrayscaleFast122x250},
}

// buildGrayscaleFast122x250 builds grayscale-fast-122x250: the entry list on a grayscale fast panel.
func buildGrayscaleFast122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildColorSlow122x250},
}

// buildColorSlow122x250 builds color-slow-122x250: the entry list on a color slow panel.
func buildColorSlow122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildColorFast122x250},
}

// buildColorFast122x250 builds color-fast-122x250: the entry list on a color fast panel.
func buildColorFast122x250(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow122x250PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow122x250Power},
}

// buildMonoSlow122x250Power builds mono-slow-122x250-power: the power actions on a 1-bit slow panel.
func buildMonoSlow122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast122x250Power},
}

// buildMonoFast122x250Power builds mono-fast-122x250-power: the power actions on a 1-bit fast panel.
func buildMonoFast122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Power},
}

// buildGrayscaleSlow122x250Power builds grayscale-slow-122x250-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast122x250Power},
}

// buildGrayscaleFast122x250Power builds grayscale-fast-122x250-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow122x250Power},
}

// buildColorSlow122x250Power builds color-slow-122x250-power: the power actions on a color slow panel.
func buildColorSlow122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast122x250Power},
}

// buildColorFast122x250Power builds color-fast-122x250-power: the power actions on a color fast panel.
func buildColorFast122x250Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow122x250ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow122x250Services},
}

// buildMonoSlow122x250Services builds mono-slow-122x250-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast122x250ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast122x250Services},
}

// buildMonoFast122x250Services builds mono-fast-122x250-services: the systemd units on a 1-bit fast panel.
func buildMonoFast122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow122x250ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow122x250Services},
}

// buildGrayscaleSlow122x250Services builds grayscale-slow-122x250-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast122x250ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast122x250Services},
}

// buildGrayscaleFast122x250Services builds grayscale-fast-122x250-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow122x250ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow122x250Services},
}

// buildColorSlow122x250Services builds color-slow-122x250-services: the systemd units on a color slow panel.
func buildColorSlow122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast122x250ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast122x250Services},
}

// buildColorFast122x250Services builds color-fast-122x250-services: the systemd units on a color fast panel.
func buildColorFast122x250Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
