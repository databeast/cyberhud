package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 480x800 panels.

var MonoSlow480x800Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoSlow480x800},
}

// buildMonoSlow480x800 builds mono-slow-480x800: the entry list on a 1-bit slow panel.
func buildMonoSlow480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x800Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
	p:  Params{BuildFn: buildMonoFast480x800},
}

// buildMonoFast480x800 builds mono-fast-480x800: the entry list on a 1-bit fast panel.
func buildMonoFast480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleSlow480x800},
}

// buildGrayscaleSlow480x800 builds grayscale-slow-480x800: the entry list on a grayscale slow panel.
func buildGrayscaleSlow480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast480x800},
}

// buildGrayscaleFast480x800 builds grayscale-fast-480x800: the entry list on a grayscale fast panel.
func buildGrayscaleFast480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{BuildFn: buildColorSlow480x800},
}

// buildColorSlow480x800 builds color-slow-480x800: the entry list on a color slow panel.
func buildColorSlow480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorFast480x800},
}

// buildColorFast480x800 builds color-fast-480x800: the entry list on a color fast panel.
func buildColorFast480x800(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow480x800PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow480x800Power},
}

// buildMonoSlow480x800Power builds mono-slow-480x800-power: the power actions on a 1-bit slow panel.
func buildMonoSlow480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x800PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast480x800Power},
}

// buildMonoFast480x800Power builds mono-fast-480x800-power: the power actions on a 1-bit fast panel.
func buildMonoFast480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x800PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Power},
}

// buildGrayscaleSlow480x800Power builds grayscale-slow-480x800-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast480x800Power},
}

// buildGrayscaleFast480x800Power builds grayscale-fast-480x800-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x800PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow480x800Power},
}

// buildColorSlow480x800Power builds color-slow-480x800-power: the power actions on a color slow panel.
func buildColorSlow480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast480x800Power},
}

// buildColorFast480x800Power builds color-fast-480x800-power: the power actions on a color fast panel.
func buildColorFast480x800Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow480x800ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow480x800Services},
}

// buildMonoSlow480x800Services builds mono-slow-480x800-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast480x800ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast480x800Services},
}

// buildMonoFast480x800Services builds mono-fast-480x800-services: the systemd units on a 1-bit fast panel.
func buildMonoFast480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow480x800ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow480x800Services},
}

// buildGrayscaleSlow480x800Services builds grayscale-slow-480x800-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast480x800ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast480x800Services},
}

// buildGrayscaleFast480x800Services builds grayscale-fast-480x800-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow480x800ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow480x800Services},
}

// buildColorSlow480x800Services builds color-slow-480x800-services: the systemd units on a color slow panel.
func buildColorSlow480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast480x800ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast480x800Services},
}

// buildColorFast480x800Services builds color-fast-480x800-services: the systemd units on a color fast panel.
func buildColorFast480x800Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
