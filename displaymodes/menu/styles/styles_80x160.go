package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 80x160 panels.

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoSlow80x160},
}

// buildMonoSlow80x160 builds mono-slow-80x160: the entry list on a 1-bit slow panel.
func buildMonoSlow80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMonoFast80x160},
}

// buildMonoFast80x160 builds mono-fast-80x160: the entry list on a 1-bit fast panel.
func buildMonoFast80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleSlow80x160},
}

// buildGrayscaleSlow80x160 builds grayscale-slow-80x160: the entry list on a grayscale slow panel.
func buildGrayscaleSlow80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

// buildGrayscaleFast80x160 builds grayscale-fast-80x160: the entry list on a grayscale fast panel.
func buildGrayscaleFast80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildColorSlow80x160},
}

// buildColorSlow80x160 builds color-slow-80x160: the entry list on a color slow panel.
func buildColorSlow80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildColorFast80x160},
}

// buildColorFast80x160 builds color-fast-80x160: the entry list on a color fast panel.
func buildColorFast80x160(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow80x160PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow80x160Power},
}

// buildMonoSlow80x160Power builds mono-slow-80x160-power: the power actions on a 1-bit slow panel.
func buildMonoSlow80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast80x160Power},
}

// buildMonoFast80x160Power builds mono-fast-80x160-power: the power actions on a 1-bit fast panel.
func buildMonoFast80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Power},
}

// buildGrayscaleSlow80x160Power builds grayscale-slow-80x160-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast80x160Power},
}

// buildGrayscaleFast80x160Power builds grayscale-fast-80x160-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow80x160Power},
}

// buildColorSlow80x160Power builds color-slow-80x160-power: the power actions on a color slow panel.
func buildColorSlow80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast80x160Power},
}

// buildColorFast80x160Power builds color-fast-80x160-power: the power actions on a color fast panel.
func buildColorFast80x160Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow80x160ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow80x160Services},
}

// buildMonoSlow80x160Services builds mono-slow-80x160-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast80x160ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast80x160Services},
}

// buildMonoFast80x160Services builds mono-fast-80x160-services: the systemd units on a 1-bit fast panel.
func buildMonoFast80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow80x160ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow80x160Services},
}

// buildGrayscaleSlow80x160Services builds grayscale-slow-80x160-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast80x160ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast80x160Services},
}

// buildGrayscaleFast80x160Services builds grayscale-fast-80x160-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow80x160ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow80x160Services},
}

// buildColorSlow80x160Services builds color-slow-80x160-services: the systemd units on a color slow panel.
func buildColorSlow80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast80x160ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast80x160Services},
}

// buildColorFast80x160Services builds color-fast-80x160-services: the systemd units on a color fast panel.
func buildColorFast80x160Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
