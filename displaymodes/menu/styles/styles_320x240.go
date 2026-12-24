package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 320x240 panels.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoSlow320x240},
}

// buildMonoSlow320x240 builds mono-slow-320x240: the entry list on a 1-bit slow panel.
func buildMonoSlow320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoFast320x240},
}

// buildMonoFast320x240 builds mono-fast-320x240: the entry list on a 1-bit fast panel.
func buildMonoFast320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

// buildGrayscaleSlow320x240 builds grayscale-slow-320x240: the entry list on a grayscale slow panel.
func buildGrayscaleSlow320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast320x240},
}

// buildGrayscaleFast320x240 builds grayscale-fast-320x240: the entry list on a grayscale fast panel.
func buildGrayscaleFast320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildColorSlow320x240},
}

// buildColorSlow320x240 builds color-slow-320x240: the entry list on a color slow panel.
func buildColorSlow320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

// buildColorFast320x240 builds color-fast-320x240: the entry list on a color fast panel.
func buildColorFast320x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow320x240PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow320x240Power},
}

// buildMonoSlow320x240Power builds mono-slow-320x240-power: the power actions on a 1-bit slow panel.
func buildMonoSlow320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x240PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast320x240Power},
}

// buildMonoFast320x240Power builds mono-fast-320x240-power: the power actions on a 1-bit fast panel.
func buildMonoFast320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Power},
}

// buildGrayscaleSlow320x240Power builds grayscale-slow-320x240-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast320x240Power},
}

// buildGrayscaleFast320x240Power builds grayscale-fast-320x240-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x240PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow320x240Power},
}

// buildColorSlow320x240Power builds color-slow-320x240-power: the power actions on a color slow panel.
func buildColorSlow320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast320x240Power},
}

// buildColorFast320x240Power builds color-fast-320x240-power: the power actions on a color fast panel.
func buildColorFast320x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow320x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow320x240Services},
}

// buildMonoSlow320x240Services builds mono-slow-320x240-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast320x240Services},
}

// buildMonoFast320x240Services builds mono-fast-320x240-services: the systemd units on a 1-bit fast panel.
func buildMonoFast320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow320x240Services},
}

// buildGrayscaleSlow320x240Services builds grayscale-slow-320x240-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast320x240Services},
}

// buildGrayscaleFast320x240Services builds grayscale-fast-320x240-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow320x240Services},
}

// buildColorSlow320x240Services builds color-slow-320x240-services: the systemd units on a color slow panel.
func buildColorSlow320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast320x240Services},
}

// buildColorFast320x240Services builds color-fast-320x240-services: the systemd units on a color fast panel.
func buildColorFast320x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
