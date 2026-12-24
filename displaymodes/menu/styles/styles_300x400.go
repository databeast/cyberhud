package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 300x400 panels.

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoSlow300x400},
}

// buildMonoSlow300x400 builds mono-slow-300x400: the entry list on a 1-bit slow panel.
func buildMonoSlow300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoFast300x400},
}

// buildMonoFast300x400 builds mono-fast-300x400: the entry list on a 1-bit fast panel.
func buildMonoFast300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleSlow300x400},
}

// buildGrayscaleSlow300x400 builds grayscale-slow-300x400: the entry list on a grayscale slow panel.
func buildGrayscaleSlow300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
	p:  Params{BuildFn: buildGrayscaleFast300x400},
}

// buildGrayscaleFast300x400 builds grayscale-fast-300x400: the entry list on a grayscale fast panel.
func buildGrayscaleFast300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildColorSlow300x400},
}

// buildColorSlow300x400 builds color-slow-300x400: the entry list on a color slow panel.
func buildColorSlow300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
	p:  Params{BuildFn: buildColorFast300x400},
}

// buildColorFast300x400 builds color-fast-300x400: the entry list on a color fast panel.
func buildColorFast300x400(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow300x400PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow300x400Power},
}

// buildMonoSlow300x400Power builds mono-slow-300x400-power: the power actions on a 1-bit slow panel.
func buildMonoSlow300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast300x400PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast300x400Power},
}

// buildMonoFast300x400Power builds mono-fast-300x400-power: the power actions on a 1-bit fast panel.
func buildMonoFast300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Power},
}

// buildGrayscaleSlow300x400Power builds grayscale-slow-300x400-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast300x400PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast300x400Power},
}

// buildGrayscaleFast300x400Power builds grayscale-fast-300x400-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow300x400Power},
}

// buildColorSlow300x400Power builds color-slow-300x400-power: the power actions on a color slow panel.
func buildColorSlow300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast300x400PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast300x400Power},
}

// buildColorFast300x400Power builds color-fast-300x400-power: the power actions on a color fast panel.
func buildColorFast300x400Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow300x400ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow300x400Services},
}

// buildMonoSlow300x400Services builds mono-slow-300x400-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast300x400ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast300x400Services},
}

// buildMonoFast300x400Services builds mono-fast-300x400-services: the systemd units on a 1-bit fast panel.
func buildMonoFast300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow300x400ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow300x400Services},
}

// buildGrayscaleSlow300x400Services builds grayscale-slow-300x400-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast300x400ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast300x400Services},
}

// buildGrayscaleFast300x400Services builds grayscale-fast-300x400-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow300x400ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow300x400Services},
}

// buildColorSlow300x400Services builds color-slow-300x400-services: the systemd units on a color slow panel.
func buildColorSlow300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast300x400ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast300x400Services},
}

// buildColorFast300x400Services builds color-fast-300x400-services: the systemd units on a color fast panel.
func buildColorFast300x400Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
