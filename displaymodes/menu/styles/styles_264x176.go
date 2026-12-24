package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 264x176 panels.

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoSlow264x176},
}

// buildMonoSlow264x176 builds mono-slow-264x176: the entry list on a 1-bit slow panel.
func buildMonoSlow264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{BuildFn: buildMonoFast264x176},
}

// buildMonoFast264x176 builds mono-fast-264x176: the entry list on a 1-bit fast panel.
func buildMonoFast264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleSlow264x176},
}

// buildGrayscaleSlow264x176 builds grayscale-slow-264x176: the entry list on a grayscale slow panel.
func buildGrayscaleSlow264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{BuildFn: buildGrayscaleFast264x176},
}

// buildGrayscaleFast264x176 builds grayscale-fast-264x176: the entry list on a grayscale fast panel.
func buildGrayscaleFast264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildColorSlow264x176},
}

// buildColorSlow264x176 builds color-slow-264x176: the entry list on a color slow panel.
func buildColorSlow264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{BuildFn: buildColorFast264x176},
}

// buildColorFast264x176 builds color-fast-264x176: the entry list on a color fast panel.
func buildColorFast264x176(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow264x176PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow264x176Power},
}

// buildMonoSlow264x176Power builds mono-slow-264x176-power: the power actions on a 1-bit slow panel.
func buildMonoSlow264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast264x176Power},
}

// buildMonoFast264x176Power builds mono-fast-264x176-power: the power actions on a 1-bit fast panel.
func buildMonoFast264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Power},
}

// buildGrayscaleSlow264x176Power builds grayscale-slow-264x176-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast264x176Power},
}

// buildGrayscaleFast264x176Power builds grayscale-fast-264x176-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow264x176Power},
}

// buildColorSlow264x176Power builds color-slow-264x176-power: the power actions on a color slow panel.
func buildColorSlow264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast264x176Power},
}

// buildColorFast264x176Power builds color-fast-264x176-power: the power actions on a color fast panel.
func buildColorFast264x176Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow264x176ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow264x176Services},
}

// buildMonoSlow264x176Services builds mono-slow-264x176-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast264x176ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast264x176Services},
}

// buildMonoFast264x176Services builds mono-fast-264x176-services: the systemd units on a 1-bit fast panel.
func buildMonoFast264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow264x176ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow264x176Services},
}

// buildGrayscaleSlow264x176Services builds grayscale-slow-264x176-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast264x176ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast264x176Services},
}

// buildGrayscaleFast264x176Services builds grayscale-fast-264x176-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow264x176ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow264x176Services},
}

// buildColorSlow264x176Services builds color-slow-264x176-services: the systemd units on a color slow panel.
func buildColorSlow264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast264x176ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast264x176Services},
}

// buildColorFast264x176Services builds color-fast-264x176-services: the systemd units on a color fast panel.
func buildColorFast264x176Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
