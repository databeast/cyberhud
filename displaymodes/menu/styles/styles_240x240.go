package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 240x240 panels.

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoSlow240x240},
}

// buildMonoSlow240x240 builds mono-slow-240x240: the entry list on a 1-bit slow panel.
func buildMonoSlow240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
	p:  Params{BuildFn: buildMonoFast240x240},
}

// buildMonoFast240x240 builds mono-fast-240x240: the entry list on a 1-bit fast panel.
func buildMonoFast240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow240x240},
}

// buildGrayscaleSlow240x240 builds grayscale-slow-240x240: the entry list on a grayscale slow panel.
func buildGrayscaleSlow240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x240},
}

// buildGrayscaleFast240x240 builds grayscale-fast-240x240: the entry list on a grayscale fast panel.
func buildGrayscaleFast240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildColorSlow240x240},
}

// buildColorSlow240x240 builds color-slow-240x240: the entry list on a color slow panel.
func buildColorSlow240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorFast240x240},
}

// buildColorFast240x240 builds color-fast-240x240: the entry list on a color fast panel.
func buildColorFast240x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x240PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x240Power},
}

// buildMonoSlow240x240Power builds mono-slow-240x240-power: the power actions on a 1-bit slow panel.
func buildMonoSlow240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x240PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast240x240Power},
}

// buildMonoFast240x240Power builds mono-fast-240x240-power: the power actions on a 1-bit fast panel.
func buildMonoFast240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Power},
}

// buildGrayscaleSlow240x240Power builds grayscale-slow-240x240-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x240Power},
}

// buildGrayscaleFast240x240Power builds grayscale-fast-240x240-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x240PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow240x240Power},
}

// buildColorSlow240x240Power builds color-slow-240x240-power: the power actions on a color slow panel.
func buildColorSlow240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast240x240Power},
}

// buildColorFast240x240Power builds color-fast-240x240-power: the power actions on a color fast panel.
func buildColorFast240x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x240Services},
}

// buildMonoSlow240x240Services builds mono-slow-240x240-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast240x240Services},
}

// buildMonoFast240x240Services builds mono-fast-240x240-services: the systemd units on a 1-bit fast panel.
func buildMonoFast240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x240Services},
}

// buildGrayscaleSlow240x240Services builds grayscale-slow-240x240-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x240Services},
}

// buildGrayscaleFast240x240Services builds grayscale-fast-240x240-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow240x240Services},
}

// buildColorSlow240x240Services builds color-slow-240x240-services: the systemd units on a color slow panel.
func buildColorSlow240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast240x240Services},
}

// buildColorFast240x240Services builds color-fast-240x240-services: the systemd units on a color fast panel.
func buildColorFast240x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
