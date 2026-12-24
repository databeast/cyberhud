package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 160x128 panels.

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoSlow160x128},
}

// buildMonoSlow160x128 builds mono-slow-160x128: the entry list on a 1-bit slow panel.
func buildMonoSlow160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
	p:  Params{BuildFn: buildMonoFast160x128},
}

// buildMonoFast160x128 builds mono-fast-160x128: the entry list on a 1-bit fast panel.
func buildMonoFast160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow160x128},
}

// buildGrayscaleSlow160x128 builds grayscale-slow-160x128: the entry list on a grayscale slow panel.
func buildGrayscaleSlow160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast160x128},
}

// buildGrayscaleFast160x128 builds grayscale-fast-160x128: the entry list on a grayscale fast panel.
func buildGrayscaleFast160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildColorSlow160x128},
}

// buildColorSlow160x128 builds color-slow-160x128: the entry list on a color slow panel.
func buildColorSlow160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorFast160x128},
}

// buildColorFast160x128 builds color-fast-160x128: the entry list on a color fast panel.
func buildColorFast160x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow160x128PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow160x128Power},
}

// buildMonoSlow160x128Power builds mono-slow-160x128-power: the power actions on a 1-bit slow panel.
func buildMonoSlow160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast160x128Power},
}

// buildMonoFast160x128Power builds mono-fast-160x128-power: the power actions on a 1-bit fast panel.
func buildMonoFast160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Power},
}

// buildGrayscaleSlow160x128Power builds grayscale-slow-160x128-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast160x128Power},
}

// buildGrayscaleFast160x128Power builds grayscale-fast-160x128-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow160x128Power},
}

// buildColorSlow160x128Power builds color-slow-160x128-power: the power actions on a color slow panel.
func buildColorSlow160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast160x128Power},
}

// buildColorFast160x128Power builds color-fast-160x128-power: the power actions on a color fast panel.
func buildColorFast160x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow160x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow160x128Services},
}

// buildMonoSlow160x128Services builds mono-slow-160x128-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast160x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast160x128Services},
}

// buildMonoFast160x128Services builds mono-fast-160x128-services: the systemd units on a 1-bit fast panel.
func buildMonoFast160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow160x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow160x128Services},
}

// buildGrayscaleSlow160x128Services builds grayscale-slow-160x128-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast160x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast160x128Services},
}

// buildGrayscaleFast160x128Services builds grayscale-fast-160x128-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow160x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow160x128Services},
}

// buildColorSlow160x128Services builds color-slow-160x128-services: the systemd units on a color slow panel.
func buildColorSlow160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast160x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast160x128Services},
}

// buildColorFast160x128Services builds color-fast-160x128-services: the systemd units on a color fast panel.
func buildColorFast160x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
