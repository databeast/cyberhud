package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 296x128 panels.

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoSlow296x128},
}

// buildMonoSlow296x128 builds mono-slow-296x128: the entry list on a 1-bit slow panel.
func buildMonoSlow296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{BuildFn: buildMonoFast296x128},
}

// buildMonoFast296x128 builds mono-fast-296x128: the entry list on a 1-bit fast panel.
func buildMonoFast296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow296x128},
}

// buildGrayscaleSlow296x128 builds grayscale-slow-296x128: the entry list on a grayscale slow panel.
func buildGrayscaleSlow296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast296x128},
}

// buildGrayscaleFast296x128 builds grayscale-fast-296x128: the entry list on a grayscale fast panel.
func buildGrayscaleFast296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildColorSlow296x128},
}

// buildColorSlow296x128 builds color-slow-296x128: the entry list on a color slow panel.
func buildColorSlow296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{BuildFn: buildColorFast296x128},
}

// buildColorFast296x128 builds color-fast-296x128: the entry list on a color fast panel.
func buildColorFast296x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow296x128PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow296x128Power},
}

// buildMonoSlow296x128Power builds mono-slow-296x128-power: the power actions on a 1-bit slow panel.
func buildMonoSlow296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast296x128Power},
}

// buildMonoFast296x128Power builds mono-fast-296x128-power: the power actions on a 1-bit fast panel.
func buildMonoFast296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Power},
}

// buildGrayscaleSlow296x128Power builds grayscale-slow-296x128-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast296x128Power},
}

// buildGrayscaleFast296x128Power builds grayscale-fast-296x128-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow296x128Power},
}

// buildColorSlow296x128Power builds color-slow-296x128-power: the power actions on a color slow panel.
func buildColorSlow296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast296x128Power},
}

// buildColorFast296x128Power builds color-fast-296x128-power: the power actions on a color fast panel.
func buildColorFast296x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow296x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow296x128Services},
}

// buildMonoSlow296x128Services builds mono-slow-296x128-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast296x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast296x128Services},
}

// buildMonoFast296x128Services builds mono-fast-296x128-services: the systemd units on a 1-bit fast panel.
func buildMonoFast296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow296x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow296x128Services},
}

// buildGrayscaleSlow296x128Services builds grayscale-slow-296x128-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast296x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast296x128Services},
}

// buildGrayscaleFast296x128Services builds grayscale-fast-296x128-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow296x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow296x128Services},
}

// buildColorSlow296x128Services builds color-slow-296x128-services: the systemd units on a color slow panel.
func buildColorSlow296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast296x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast296x128Services},
}

// buildColorFast296x128Services builds color-fast-296x128-services: the systemd units on a color fast panel.
func buildColorFast296x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
