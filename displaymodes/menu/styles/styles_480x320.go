package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 480x320 panels.

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoSlow480x320},
}

// buildMonoSlow480x320 builds mono-slow-480x320: the entry list on a 1-bit slow panel.
func buildMonoSlow480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{BuildFn: buildMonoFast480x320},
}

// buildMonoFast480x320 builds mono-fast-480x320: the entry list on a 1-bit fast panel.
func buildMonoFast480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow480x320},
}

// buildGrayscaleSlow480x320 builds grayscale-slow-480x320: the entry list on a grayscale slow panel.
func buildGrayscaleSlow480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast480x320},
}

// buildGrayscaleFast480x320 builds grayscale-fast-480x320: the entry list on a grayscale fast panel.
func buildGrayscaleFast480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildColorSlow480x320},
}

// buildColorSlow480x320 builds color-slow-480x320: the entry list on a color slow panel.
func buildColorSlow480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

// buildColorFast480x320 builds color-fast-480x320: the entry list on a color fast panel.
func buildColorFast480x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow480x320PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow480x320Power},
}

// buildMonoSlow480x320Power builds mono-slow-480x320-power: the power actions on a 1-bit slow panel.
func buildMonoSlow480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x320PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast480x320Power},
}

// buildMonoFast480x320Power builds mono-fast-480x320-power: the power actions on a 1-bit fast panel.
func buildMonoFast480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x320PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Power},
}

// buildGrayscaleSlow480x320Power builds grayscale-slow-480x320-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x320PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast480x320Power},
}

// buildGrayscaleFast480x320Power builds grayscale-fast-480x320-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x320PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow480x320Power},
}

// buildColorSlow480x320Power builds color-slow-480x320-power: the power actions on a color slow panel.
func buildColorSlow480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast480x320Power},
}

// buildColorFast480x320Power builds color-fast-480x320-power: the power actions on a color fast panel.
func buildColorFast480x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow480x320ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow480x320Services},
}

// buildMonoSlow480x320Services builds mono-slow-480x320-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x320ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast480x320Services},
}

// buildMonoFast480x320Services builds mono-fast-480x320-services: the systemd units on a 1-bit fast panel.
func buildMonoFast480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x320ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow480x320Services},
}

// buildGrayscaleSlow480x320Services builds grayscale-slow-480x320-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x320ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast480x320Services},
}

// buildGrayscaleFast480x320Services builds grayscale-fast-480x320-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x320ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow480x320Services},
}

// buildColorSlow480x320Services builds color-slow-480x320-services: the systemd units on a color slow panel.
func buildColorSlow480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x320ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast480x320Services},
}

// buildColorFast480x320Services builds color-fast-480x320-services: the systemd units on a color fast panel.
func buildColorFast480x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
