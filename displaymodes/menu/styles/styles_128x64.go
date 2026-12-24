package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 128x64 panels.

var MonoSlow128x64Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoSlow128x64},
}

// buildMonoSlow128x64 builds mono-slow-128x64: the entry list on a 1-bit slow panel.
func buildMonoSlow128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoFast128x64},
}

// buildMonoFast128x64 builds mono-fast-128x64: the entry list on a 1-bit fast panel.
func buildMonoFast128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x64Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleSlow128x64},
}

// buildGrayscaleSlow128x64 builds grayscale-slow-128x64: the entry list on a grayscale slow panel.
func buildGrayscaleSlow128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x64Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{BuildFn: buildGrayscaleFast128x64},
}

// buildGrayscaleFast128x64 builds grayscale-fast-128x64: the entry list on a grayscale fast panel.
func buildGrayscaleFast128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x64Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	p:  Params{BuildFn: buildColorSlow128x64},
}

// buildColorSlow128x64 builds color-slow-128x64: the entry list on a color slow panel.
func buildColorSlow128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x64Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
	p:  Params{BuildFn: buildColorFast128x64},
}

// buildColorFast128x64 builds color-fast-128x64: the entry list on a color fast panel.
func buildColorFast128x64(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x64PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x64Power},
}

// buildMonoSlow128x64Power builds mono-slow-128x64-power: the power actions on a 1-bit slow panel.
func buildMonoSlow128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast128x64Power},
}

// buildMonoFast128x64Power builds mono-fast-128x64-power: the power actions on a 1-bit fast panel.
func buildMonoFast128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x64PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Power},
}

// buildGrayscaleSlow128x64Power builds grayscale-slow-128x64-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x64PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x64Power},
}

// buildGrayscaleFast128x64Power builds grayscale-fast-128x64-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x64PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow128x64Power},
}

// buildColorSlow128x64Power builds color-slow-128x64-power: the power actions on a color slow panel.
func buildColorSlow128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x64PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast128x64Power},
}

// buildColorFast128x64Power builds color-fast-128x64-power: the power actions on a color fast panel.
func buildColorFast128x64Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x64ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x64Services},
}

// buildMonoSlow128x64Services builds mono-slow-128x64-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x64ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast128x64Services},
}

// buildMonoFast128x64Services builds mono-fast-128x64-services: the systemd units on a 1-bit fast panel.
func buildMonoFast128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x64ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x64Services},
}

// buildGrayscaleSlow128x64Services builds grayscale-slow-128x64-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x64ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x64Services},
}

// buildGrayscaleFast128x64Services builds grayscale-fast-128x64-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x64ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow128x64Services},
}

// buildColorSlow128x64Services builds color-slow-128x64-services: the systemd units on a color slow panel.
func buildColorSlow128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x64ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast128x64Services},
}

// buildColorFast128x64Services builds color-fast-128x64-services: the systemd units on a color fast panel.
func buildColorFast128x64Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
