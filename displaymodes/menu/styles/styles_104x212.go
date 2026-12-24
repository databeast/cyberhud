package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 104x212 panels.

var MonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildMonoSlow104x212},
}

// buildMonoSlow104x212 builds mono-slow-104x212: the entry list on a 1-bit slow panel.
func buildMonoSlow104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast104x212Style = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
	p:  Params{BuildFn: buildMonoFast104x212},
}

// buildMonoFast104x212 builds mono-fast-104x212: the entry list on a 1-bit fast panel.
func buildMonoFast104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleSlow104x212},
}

// buildGrayscaleSlow104x212 builds grayscale-slow-104x212: the entry list on a grayscale slow panel.
func buildGrayscaleSlow104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast104x212Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
	p:  Params{BuildFn: buildGrayscaleFast104x212},
}

// buildGrayscaleFast104x212 builds grayscale-fast-104x212: the entry list on a grayscale fast panel.
func buildGrayscaleFast104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildColorSlow104x212},
}

// buildColorSlow104x212 builds color-slow-104x212: the entry list on a color slow panel.
func buildColorSlow104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast104x212Style = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
	p:  Params{BuildFn: buildColorFast104x212},
}

// buildColorFast104x212 builds color-fast-104x212: the entry list on a color fast panel.
func buildColorFast104x212(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow104x212PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow104x212Power},
}

// buildMonoSlow104x212Power builds mono-slow-104x212-power: the power actions on a 1-bit slow panel.
func buildMonoSlow104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast104x212PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast104x212Power},
}

// buildMonoFast104x212Power builds mono-fast-104x212-power: the power actions on a 1-bit fast panel.
func buildMonoFast104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Power},
}

// buildGrayscaleSlow104x212Power builds grayscale-slow-104x212-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast104x212PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast104x212Power},
}

// buildGrayscaleFast104x212Power builds grayscale-fast-104x212-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow104x212Power},
}

// buildColorSlow104x212Power builds color-slow-104x212-power: the power actions on a color slow panel.
func buildColorSlow104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast104x212PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast104x212Power},
}

// buildColorFast104x212Power builds color-fast-104x212-power: the power actions on a color fast panel.
func buildColorFast104x212Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow104x212ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow104x212Services},
}

// buildMonoSlow104x212Services builds mono-slow-104x212-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast104x212ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast104x212Services},
}

// buildMonoFast104x212Services builds mono-fast-104x212-services: the systemd units on a 1-bit fast panel.
func buildMonoFast104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow104x212ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow104x212Services},
}

// buildGrayscaleSlow104x212Services builds grayscale-slow-104x212-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast104x212ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast104x212Services},
}

// buildGrayscaleFast104x212Services builds grayscale-fast-104x212-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow104x212ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow104x212Services},
}

// buildColorSlow104x212Services builds color-slow-104x212-services: the systemd units on a color slow panel.
func buildColorSlow104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast104x212ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast104x212Services},
}

// buildColorFast104x212Services builds color-fast-104x212-services: the systemd units on a color fast panel.
func buildColorFast104x212Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
