package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 176x264 panels.

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoSlow176x264},
}

// buildMonoSlow176x264 builds mono-slow-176x264: the entry list on a 1-bit slow panel.
func buildMonoSlow176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
	p:  Params{BuildFn: buildMonoFast176x264},
}

// buildMonoFast176x264 builds mono-fast-176x264: the entry list on a 1-bit fast panel.
func buildMonoFast176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleSlow176x264},
}

// buildGrayscaleSlow176x264 builds grayscale-slow-176x264: the entry list on a grayscale slow panel.
func buildGrayscaleSlow176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	p:  Params{BuildFn: buildGrayscaleFast176x264},
}

// buildGrayscaleFast176x264 builds grayscale-fast-176x264: the entry list on a grayscale fast panel.
func buildGrayscaleFast176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildColorSlow176x264},
}

// buildColorSlow176x264 builds color-slow-176x264: the entry list on a color slow panel.
func buildColorSlow176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
	p:  Params{BuildFn: buildColorFast176x264},
}

// buildColorFast176x264 builds color-fast-176x264: the entry list on a color fast panel.
func buildColorFast176x264(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow176x264PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow176x264Power},
}

// buildMonoSlow176x264Power builds mono-slow-176x264-power: the power actions on a 1-bit slow panel.
func buildMonoSlow176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast176x264PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast176x264Power},
}

// buildMonoFast176x264Power builds mono-fast-176x264-power: the power actions on a 1-bit fast panel.
func buildMonoFast176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Power},
}

// buildGrayscaleSlow176x264Power builds grayscale-slow-176x264-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast176x264PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast176x264Power},
}

// buildGrayscaleFast176x264Power builds grayscale-fast-176x264-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow176x264Power},
}

// buildColorSlow176x264Power builds color-slow-176x264-power: the power actions on a color slow panel.
func buildColorSlow176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast176x264PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast176x264Power},
}

// buildColorFast176x264Power builds color-fast-176x264-power: the power actions on a color fast panel.
func buildColorFast176x264Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow176x264ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow176x264Services},
}

// buildMonoSlow176x264Services builds mono-slow-176x264-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast176x264ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast176x264Services},
}

// buildMonoFast176x264Services builds mono-fast-176x264-services: the systemd units on a 1-bit fast panel.
func buildMonoFast176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow176x264ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow176x264Services},
}

// buildGrayscaleSlow176x264Services builds grayscale-slow-176x264-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast176x264ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast176x264Services},
}

// buildGrayscaleFast176x264Services builds grayscale-fast-176x264-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow176x264ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow176x264Services},
}

// buildColorSlow176x264Services builds color-slow-176x264-services: the systemd units on a color slow panel.
func buildColorSlow176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast176x264ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast176x264Services},
}

// buildColorFast176x264Services builds color-fast-176x264-services: the systemd units on a color fast panel.
func buildColorFast176x264Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
