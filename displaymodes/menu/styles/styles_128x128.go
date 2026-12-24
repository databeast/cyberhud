package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 128x128 panels.

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoSlow128x128},
}

// buildMonoSlow128x128 builds mono-slow-128x128: the entry list on a 1-bit slow panel.
func buildMonoSlow128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoFast128x128},
}

// buildMonoFast128x128 builds mono-fast-128x128: the entry list on a 1-bit fast panel.
func buildMonoFast128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleSlow128x128},
}

// buildGrayscaleSlow128x128 builds grayscale-slow-128x128: the entry list on a grayscale slow panel.
func buildGrayscaleSlow128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

// buildGrayscaleFast128x128 builds grayscale-fast-128x128: the entry list on a grayscale fast panel.
func buildGrayscaleFast128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{BuildFn: buildColorSlow128x128},
}

// buildColorSlow128x128 builds color-slow-128x128: the entry list on a color slow panel.
func buildColorSlow128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{BuildFn: buildColorFast128x128},
}

// buildColorFast128x128 builds color-fast-128x128: the entry list on a color fast panel.
func buildColorFast128x128(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x128PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x128Power},
}

// buildMonoSlow128x128Power builds mono-slow-128x128-power: the power actions on a 1-bit slow panel.
func buildMonoSlow128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x128PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast128x128Power},
}

// buildMonoFast128x128Power builds mono-fast-128x128-power: the power actions on a 1-bit fast panel.
func buildMonoFast128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Power},
}

// buildGrayscaleSlow128x128Power builds grayscale-slow-128x128-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x128Power},
}

// buildGrayscaleFast128x128Power builds grayscale-fast-128x128-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x128PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow128x128Power},
}

// buildColorSlow128x128Power builds color-slow-128x128-power: the power actions on a color slow panel.
func buildColorSlow128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast128x128Power},
}

// buildColorFast128x128Power builds color-fast-128x128-power: the power actions on a color fast panel.
func buildColorFast128x128Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x128Services},
}

// buildMonoSlow128x128Services builds mono-slow-128x128-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x128ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast128x128Services},
}

// buildMonoFast128x128Services builds mono-fast-128x128-services: the systemd units on a 1-bit fast panel.
func buildMonoFast128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x128Services},
}

// buildGrayscaleSlow128x128Services builds grayscale-slow-128x128-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x128ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x128Services},
}

// buildGrayscaleFast128x128Services builds grayscale-fast-128x128-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow128x128Services},
}

// buildColorSlow128x128Services builds color-slow-128x128-services: the systemd units on a color slow panel.
func buildColorSlow128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x128ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast128x128Services},
}

// buildColorFast128x128Services builds color-fast-128x128-services: the systemd units on a color fast panel.
func buildColorFast128x128Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
