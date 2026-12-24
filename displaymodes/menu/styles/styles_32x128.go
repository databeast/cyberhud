package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 32x128 panels.

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoSlow32x128},
}

// buildMonoSlow32x128 builds mono-slow-32x128: the entry list on a 1-bit slow panel.
func buildMonoSlow32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoFast32x128},
}

// buildMonoFast32x128 builds mono-fast-32x128: the entry list on a 1-bit fast panel.
func buildMonoFast32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow32x128},
}

// buildGrayscaleSlow32x128 builds grayscale-slow-32x128: the entry list on a grayscale slow panel.
func buildGrayscaleSlow32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast32x128},
}

// buildGrayscaleFast32x128 builds grayscale-fast-32x128: the entry list on a grayscale fast panel.
func buildGrayscaleFast32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildColorSlow32x128},
}

// buildColorSlow32x128 builds color-slow-32x128: the entry list on a color slow panel.
func buildColorSlow32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
	p:  Params{BuildFn: buildColorFast32x128},
}

// buildColorFast32x128 builds color-fast-32x128: the entry list on a color fast panel.
func buildColorFast32x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow32x128PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow32x128Power},
}

// buildMonoSlow32x128Power builds mono-slow-32x128-power: the power actions on a 1-bit slow panel.
func buildMonoSlow32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast32x128PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast32x128Power},
}

// buildMonoFast32x128Power builds mono-fast-32x128-power: the power actions on a 1-bit fast panel.
func buildMonoFast32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow32x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Power},
}

// buildGrayscaleSlow32x128Power builds grayscale-slow-32x128-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast32x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast32x128Power},
}

// buildGrayscaleFast32x128Power builds grayscale-fast-32x128-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow32x128PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow32x128Power},
}

// buildColorSlow32x128Power builds color-slow-32x128-power: the power actions on a color slow panel.
func buildColorSlow32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast32x128PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast32x128Power},
}

// buildColorFast32x128Power builds color-fast-32x128-power: the power actions on a color fast panel.
func buildColorFast32x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow32x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow32x128Services},
}

// buildMonoSlow32x128Services builds mono-slow-32x128-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast32x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast32x128Services},
}

// buildMonoFast32x128Services builds mono-fast-32x128-services: the systemd units on a 1-bit fast panel.
func buildMonoFast32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow32x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow32x128Services},
}

// buildGrayscaleSlow32x128Services builds grayscale-slow-32x128-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast32x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast32x128Services},
}

// buildGrayscaleFast32x128Services builds grayscale-fast-32x128-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow32x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow32x128Services},
}

// buildColorSlow32x128Services builds color-slow-32x128-services: the systemd units on a color slow panel.
func buildColorSlow32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast32x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast32x128Services},
}

// buildColorFast32x128Services builds color-fast-32x128-services: the systemd units on a color fast panel.
func buildColorFast32x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
