package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 240x320 panels.

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoSlow240x320},
}

// buildMonoSlow240x320 builds mono-slow-240x320: the entry list on a 1-bit slow panel.
func buildMonoSlow240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
	p:  Params{BuildFn: buildMonoFast240x320},
}

// buildMonoFast240x320 builds mono-fast-240x320: the entry list on a 1-bit fast panel.
func buildMonoFast240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleSlow240x320},
}

// buildGrayscaleSlow240x320 builds grayscale-slow-240x320: the entry list on a grayscale slow panel.
func buildGrayscaleSlow240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x320},
}

// buildGrayscaleFast240x320 builds grayscale-fast-240x320: the entry list on a grayscale fast panel.
func buildGrayscaleFast240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildColorSlow240x320},
}

// buildColorSlow240x320 builds color-slow-240x320: the entry list on a color slow panel.
func buildColorSlow240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildColorFast240x320},
}

// buildColorFast240x320 builds color-fast-240x320: the entry list on a color fast panel.
func buildColorFast240x320(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x320PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x320Power},
}

// buildMonoSlow240x320Power builds mono-slow-240x320-power: the power actions on a 1-bit slow panel.
func buildMonoSlow240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x320PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast240x320Power},
}

// buildMonoFast240x320Power builds mono-fast-240x320-power: the power actions on a 1-bit fast panel.
func buildMonoFast240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Power},
}

// buildGrayscaleSlow240x320Power builds grayscale-slow-240x320-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x320Power},
}

// buildGrayscaleFast240x320Power builds grayscale-fast-240x320-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow240x320Power},
}

// buildColorSlow240x320Power builds color-slow-240x320-power: the power actions on a color slow panel.
func buildColorSlow240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast240x320Power},
}

// buildColorFast240x320Power builds color-fast-240x320-power: the power actions on a color fast panel.
func buildColorFast240x320Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x320ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x320Services},
}

// buildMonoSlow240x320Services builds mono-slow-240x320-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x320ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast240x320Services},
}

// buildMonoFast240x320Services builds mono-fast-240x320-services: the systemd units on a 1-bit fast panel.
func buildMonoFast240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x320ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x320Services},
}

// buildGrayscaleSlow240x320Services builds grayscale-slow-240x320-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x320ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x320Services},
}

// buildGrayscaleFast240x320Services builds grayscale-fast-240x320-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x320ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow240x320Services},
}

// buildColorSlow240x320Services builds color-slow-240x320-services: the systemd units on a color slow panel.
func buildColorSlow240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x320ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast240x320Services},
}

// buildColorFast240x320Services builds color-fast-240x320-services: the systemd units on a color fast panel.
func buildColorFast240x320Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
