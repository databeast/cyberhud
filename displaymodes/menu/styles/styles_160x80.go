package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 160x80 panels.

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoSlow160x80},
}

// buildMonoSlow160x80 builds mono-slow-160x80: the entry list on a 1-bit slow panel.
func buildMonoSlow160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
	p:  Params{BuildFn: buildMonoFast160x80},
}

// buildMonoFast160x80 builds mono-fast-160x80: the entry list on a 1-bit fast panel.
func buildMonoFast160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleSlow160x80},
}

// buildGrayscaleSlow160x80 builds grayscale-slow-160x80: the entry list on a grayscale slow panel.
func buildGrayscaleSlow160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast160x80},
}

// buildGrayscaleFast160x80 builds grayscale-fast-160x80: the entry list on a grayscale fast panel.
func buildGrayscaleFast160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildColorSlow160x80},
}

// buildColorSlow160x80 builds color-slow-160x80: the entry list on a color slow panel.
func buildColorSlow160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorFast160x80},
}

// buildColorFast160x80 builds color-fast-160x80: the entry list on a color fast panel.
func buildColorFast160x80(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow160x80PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow160x80Power},
}

// buildMonoSlow160x80Power builds mono-slow-160x80-power: the power actions on a 1-bit slow panel.
func buildMonoSlow160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x80PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast160x80Power},
}

// buildMonoFast160x80Power builds mono-fast-160x80-power: the power actions on a 1-bit fast panel.
func buildMonoFast160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x80PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Power},
}

// buildGrayscaleSlow160x80Power builds grayscale-slow-160x80-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast160x80Power},
}

// buildGrayscaleFast160x80Power builds grayscale-fast-160x80-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x80PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow160x80Power},
}

// buildColorSlow160x80Power builds color-slow-160x80-power: the power actions on a color slow panel.
func buildColorSlow160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast160x80Power},
}

// buildColorFast160x80Power builds color-fast-160x80-power: the power actions on a color fast panel.
func buildColorFast160x80Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow160x80ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow160x80Services},
}

// buildMonoSlow160x80Services builds mono-slow-160x80-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x80ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast160x80Services},
}

// buildMonoFast160x80Services builds mono-fast-160x80-services: the systemd units on a 1-bit fast panel.
func buildMonoFast160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x80ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow160x80Services},
}

// buildGrayscaleSlow160x80Services builds grayscale-slow-160x80-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x80ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast160x80Services},
}

// buildGrayscaleFast160x80Services builds grayscale-fast-160x80-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x80ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow160x80Services},
}

// buildColorSlow160x80Services builds color-slow-160x80-services: the systemd units on a color slow panel.
func buildColorSlow160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x80ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast160x80Services},
}

// buildColorFast160x80Services builds color-fast-160x80-services: the systemd units on a color fast panel.
func buildColorFast160x80Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
