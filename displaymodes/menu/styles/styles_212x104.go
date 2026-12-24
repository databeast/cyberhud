package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 212x104 panels.

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoSlow212x104},
}

// buildMonoSlow212x104 builds mono-slow-212x104: the entry list on a 1-bit slow panel.
func buildMonoSlow212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
	p:  Params{BuildFn: buildMonoFast212x104},
}

// buildMonoFast212x104 builds mono-fast-212x104: the entry list on a 1-bit fast panel.
func buildMonoFast212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleSlow212x104},
}

// buildGrayscaleSlow212x104 builds grayscale-slow-212x104: the entry list on a grayscale slow panel.
func buildGrayscaleSlow212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{BuildFn: buildGrayscaleFast212x104},
}

// buildGrayscaleFast212x104 builds grayscale-fast-212x104: the entry list on a grayscale fast panel.
func buildGrayscaleFast212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildColorSlow212x104},
}

// buildColorSlow212x104 builds color-slow-212x104: the entry list on a color slow panel.
func buildColorSlow212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{BuildFn: buildColorFast212x104},
}

// buildColorFast212x104 builds color-fast-212x104: the entry list on a color fast panel.
func buildColorFast212x104(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow212x104PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow212x104Power},
}

// buildMonoSlow212x104Power builds mono-slow-212x104-power: the power actions on a 1-bit slow panel.
func buildMonoSlow212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast212x104Power},
}

// buildMonoFast212x104Power builds mono-fast-212x104-power: the power actions on a 1-bit fast panel.
func buildMonoFast212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Power},
}

// buildGrayscaleSlow212x104Power builds grayscale-slow-212x104-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast212x104Power},
}

// buildGrayscaleFast212x104Power builds grayscale-fast-212x104-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow212x104Power},
}

// buildColorSlow212x104Power builds color-slow-212x104-power: the power actions on a color slow panel.
func buildColorSlow212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast212x104Power},
}

// buildColorFast212x104Power builds color-fast-212x104-power: the power actions on a color fast panel.
func buildColorFast212x104Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow212x104ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow212x104Services},
}

// buildMonoSlow212x104Services builds mono-slow-212x104-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast212x104ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast212x104Services},
}

// buildMonoFast212x104Services builds mono-fast-212x104-services: the systemd units on a 1-bit fast panel.
func buildMonoFast212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow212x104ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow212x104Services},
}

// buildGrayscaleSlow212x104Services builds grayscale-slow-212x104-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast212x104ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast212x104Services},
}

// buildGrayscaleFast212x104Services builds grayscale-fast-212x104-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow212x104ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow212x104Services},
}

// buildColorSlow212x104Services builds color-slow-212x104-services: the systemd units on a color slow panel.
func buildColorSlow212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast212x104ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast212x104Services},
}

// buildColorFast212x104Services builds color-fast-212x104-services: the systemd units on a color fast panel.
func buildColorFast212x104Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
