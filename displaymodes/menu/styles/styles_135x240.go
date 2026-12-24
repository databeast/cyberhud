package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 135x240 panels.

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoSlow135x240},
}

// buildMonoSlow135x240 builds mono-slow-135x240: the entry list on a 1-bit slow panel.
func buildMonoSlow135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
	p:  Params{BuildFn: buildMonoFast135x240},
}

// buildMonoFast135x240 builds mono-fast-135x240: the entry list on a 1-bit fast panel.
func buildMonoFast135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow135x240},
}

// buildGrayscaleSlow135x240 builds grayscale-slow-135x240: the entry list on a grayscale slow panel.
func buildGrayscaleSlow135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast135x240},
}

// buildGrayscaleFast135x240 builds grayscale-fast-135x240: the entry list on a grayscale fast panel.
func buildGrayscaleFast135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildColorSlow135x240},
}

// buildColorSlow135x240 builds color-slow-135x240: the entry list on a color slow panel.
func buildColorSlow135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorFast135x240},
}

// buildColorFast135x240 builds color-fast-135x240: the entry list on a color fast panel.
func buildColorFast135x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow135x240PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow135x240Power},
}

// buildMonoSlow135x240Power builds mono-slow-135x240-power: the power actions on a 1-bit slow panel.
func buildMonoSlow135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast135x240PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast135x240Power},
}

// buildMonoFast135x240Power builds mono-fast-135x240-power: the power actions on a 1-bit fast panel.
func buildMonoFast135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow135x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Power},
}

// buildGrayscaleSlow135x240Power builds grayscale-slow-135x240-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast135x240PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast135x240Power},
}

// buildGrayscaleFast135x240Power builds grayscale-fast-135x240-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow135x240PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow135x240Power},
}

// buildColorSlow135x240Power builds color-slow-135x240-power: the power actions on a color slow panel.
func buildColorSlow135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast135x240Power},
}

// buildColorFast135x240Power builds color-fast-135x240-power: the power actions on a color fast panel.
func buildColorFast135x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow135x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow135x240Services},
}

// buildMonoSlow135x240Services builds mono-slow-135x240-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast135x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast135x240Services},
}

// buildMonoFast135x240Services builds mono-fast-135x240-services: the systemd units on a 1-bit fast panel.
func buildMonoFast135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow135x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow135x240Services},
}

// buildGrayscaleSlow135x240Services builds grayscale-slow-135x240-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast135x240ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast135x240Services},
}

// buildGrayscaleFast135x240Services builds grayscale-fast-135x240-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow135x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow135x240Services},
}

// buildColorSlow135x240Services builds color-slow-135x240-services: the systemd units on a color slow panel.
func buildColorSlow135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast135x240ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast135x240Services},
}

// buildColorFast135x240Services builds color-fast-135x240-services: the systemd units on a color fast panel.
func buildColorFast135x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
