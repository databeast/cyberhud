package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 240x135 panels.

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoSlow240x135},
}

// buildMonoSlow240x135 builds mono-slow-240x135: the entry list on a 1-bit slow panel.
func buildMonoSlow240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
	p:  Params{BuildFn: buildMonoFast240x135},
}

// buildMonoFast240x135 builds mono-fast-240x135: the entry list on a 1-bit fast panel.
func buildMonoFast240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleSlow240x135},
}

// buildGrayscaleSlow240x135 builds grayscale-slow-240x135: the entry list on a grayscale slow panel.
func buildGrayscaleSlow240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

// buildGrayscaleFast240x135 builds grayscale-fast-240x135: the entry list on a grayscale fast panel.
func buildGrayscaleFast240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildColorSlow240x135},
}

// buildColorSlow240x135 builds color-slow-240x135: the entry list on a color slow panel.
func buildColorSlow240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorFast240x135},
}

// buildColorFast240x135 builds color-fast-240x135: the entry list on a color fast panel.
func buildColorFast240x135(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x135PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x135Power},
}

// buildMonoSlow240x135Power builds mono-slow-240x135-power: the power actions on a 1-bit slow panel.
func buildMonoSlow240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x135PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast240x135Power},
}

// buildMonoFast240x135Power builds mono-fast-240x135-power: the power actions on a 1-bit fast panel.
func buildMonoFast240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x135PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Power},
}

// buildGrayscaleSlow240x135Power builds grayscale-slow-240x135-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x135PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x135Power},
}

// buildGrayscaleFast240x135Power builds grayscale-fast-240x135-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x135PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow240x135Power},
}

// buildColorSlow240x135Power builds color-slow-240x135-power: the power actions on a color slow panel.
func buildColorSlow240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x135PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast240x135Power},
}

// buildColorFast240x135Power builds color-fast-240x135-power: the power actions on a color fast panel.
func buildColorFast240x135Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow240x135ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow240x135Services},
}

// buildMonoSlow240x135Services builds mono-slow-240x135-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast240x135ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast240x135Services},
}

// buildMonoFast240x135Services builds mono-fast-240x135-services: the systemd units on a 1-bit fast panel.
func buildMonoFast240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow240x135ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow240x135Services},
}

// buildGrayscaleSlow240x135Services builds grayscale-slow-240x135-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast240x135ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast240x135Services},
}

// buildGrayscaleFast240x135Services builds grayscale-fast-240x135-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow240x135ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow240x135Services},
}

// buildColorSlow240x135Services builds color-slow-240x135-services: the systemd units on a color slow panel.
func buildColorSlow240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast240x135ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast240x135Services},
}

// buildColorFast240x135Services builds color-fast-240x135-services: the systemd units on a color fast panel.
func buildColorFast240x135Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
