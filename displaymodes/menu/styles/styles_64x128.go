package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 64x128 panels.

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

// buildMonoSlow64x128 builds mono-slow-64x128: the entry list on a 1-bit slow panel.
func buildMonoSlow64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoFast64x128},
}

// buildMonoFast64x128 builds mono-fast-64x128: the entry list on a 1-bit fast panel.
func buildMonoFast64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow64x128},
}

// buildGrayscaleSlow64x128 builds grayscale-slow-64x128: the entry list on a grayscale slow panel.
func buildGrayscaleSlow64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast64x128},
}

// buildGrayscaleFast64x128 builds grayscale-fast-64x128: the entry list on a grayscale fast panel.
func buildGrayscaleFast64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildColorSlow64x128},
}

// buildColorSlow64x128 builds color-slow-64x128: the entry list on a color slow panel.
func buildColorSlow64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
	p:  Params{BuildFn: buildColorFast64x128},
}

// buildColorFast64x128 builds color-fast-64x128: the entry list on a color fast panel.
func buildColorFast64x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow64x128PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow64x128Power},
}

// buildMonoSlow64x128Power builds mono-slow-64x128-power: the power actions on a 1-bit slow panel.
func buildMonoSlow64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast64x128Power},
}

// buildMonoFast64x128Power builds mono-fast-64x128-power: the power actions on a 1-bit fast panel.
func buildMonoFast64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Power},
}

// buildGrayscaleSlow64x128Power builds grayscale-slow-64x128-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast64x128Power},
}

// buildGrayscaleFast64x128Power builds grayscale-fast-64x128-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow64x128Power},
}

// buildColorSlow64x128Power builds color-slow-64x128-power: the power actions on a color slow panel.
func buildColorSlow64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast64x128Power},
}

// buildColorFast64x128Power builds color-fast-64x128-power: the power actions on a color fast panel.
func buildColorFast64x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow64x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow64x128Services},
}

// buildMonoSlow64x128Services builds mono-slow-64x128-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast64x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast64x128Services},
}

// buildMonoFast64x128Services builds mono-fast-64x128-services: the systemd units on a 1-bit fast panel.
func buildMonoFast64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow64x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow64x128Services},
}

// buildGrayscaleSlow64x128Services builds grayscale-slow-64x128-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast64x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast64x128Services},
}

// buildGrayscaleFast64x128Services builds grayscale-fast-64x128-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow64x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow64x128Services},
}

// buildColorSlow64x128Services builds color-slow-64x128-services: the systemd units on a color slow panel.
func buildColorSlow64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast64x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast64x128Services},
}

// buildColorFast64x128Services builds color-fast-64x128-services: the systemd units on a color fast panel.
func buildColorFast64x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
