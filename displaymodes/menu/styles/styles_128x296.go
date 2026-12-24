package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 128x296 panels.

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoSlow128x296},
}

// buildMonoSlow128x296 builds mono-slow-128x296: the entry list on a 1-bit slow panel.
func buildMonoSlow128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{BuildFn: buildMonoFast128x296},
}

// buildMonoFast128x296 builds mono-fast-128x296: the entry list on a 1-bit fast panel.
func buildMonoFast128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleSlow128x296},
}

// buildGrayscaleSlow128x296 builds grayscale-slow-128x296: the entry list on a grayscale slow panel.
func buildGrayscaleSlow128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{BuildFn: buildGrayscaleFast128x296},
}

// buildGrayscaleFast128x296 builds grayscale-fast-128x296: the entry list on a grayscale fast panel.
func buildGrayscaleFast128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildColorSlow128x296},
}

// buildColorSlow128x296 builds color-slow-128x296: the entry list on a color slow panel.
func buildColorSlow128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{BuildFn: buildColorFast128x296},
}

// buildColorFast128x296 builds color-fast-128x296: the entry list on a color fast panel.
func buildColorFast128x296(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x296PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x296Power},
}

// buildMonoSlow128x296Power builds mono-slow-128x296-power: the power actions on a 1-bit slow panel.
func buildMonoSlow128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x296PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast128x296Power},
}

// buildMonoFast128x296Power builds mono-fast-128x296-power: the power actions on a 1-bit fast panel.
func buildMonoFast128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x296PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Power},
}

// buildGrayscaleSlow128x296Power builds grayscale-slow-128x296-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x296PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x296Power},
}

// buildGrayscaleFast128x296Power builds grayscale-fast-128x296-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x296PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow128x296Power},
}

// buildColorSlow128x296Power builds color-slow-128x296-power: the power actions on a color slow panel.
func buildColorSlow128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x296PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast128x296Power},
}

// buildColorFast128x296Power builds color-fast-128x296-power: the power actions on a color fast panel.
func buildColorFast128x296Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow128x296ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow128x296Services},
}

// buildMonoSlow128x296Services builds mono-slow-128x296-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast128x296ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast128x296Services},
}

// buildMonoFast128x296Services builds mono-fast-128x296-services: the systemd units on a 1-bit fast panel.
func buildMonoFast128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow128x296ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow128x296Services},
}

// buildGrayscaleSlow128x296Services builds grayscale-slow-128x296-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast128x296ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast128x296Services},
}

// buildGrayscaleFast128x296Services builds grayscale-fast-128x296-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow128x296ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow128x296Services},
}

// buildColorSlow128x296Services builds color-slow-128x296-services: the systemd units on a color slow panel.
func buildColorSlow128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast128x296ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast128x296Services},
}

// buildColorFast128x296Services builds color-fast-128x296-services: the systemd units on a color fast panel.
func buildColorFast128x296Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
