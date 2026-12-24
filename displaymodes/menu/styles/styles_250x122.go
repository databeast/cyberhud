package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 250x122 panels.

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoSlow250x122},
}

// buildMonoSlow250x122 builds mono-slow-250x122: the entry list on a 1-bit slow panel.
func buildMonoSlow250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoFast250x122},
}

// buildMonoFast250x122 builds mono-fast-250x122: the entry list on a 1-bit fast panel.
func buildMonoFast250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleSlow250x122},
}

// buildGrayscaleSlow250x122 builds grayscale-slow-250x122: the entry list on a grayscale slow panel.
func buildGrayscaleSlow250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{BuildFn: buildGrayscaleFast250x122},
}

// buildGrayscaleFast250x122 builds grayscale-fast-250x122: the entry list on a grayscale fast panel.
func buildGrayscaleFast250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildColorSlow250x122},
}

// buildColorSlow250x122 builds color-slow-250x122: the entry list on a color slow panel.
func buildColorSlow250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{BuildFn: buildColorFast250x122},
}

// buildColorFast250x122 builds color-fast-250x122: the entry list on a color fast panel.
func buildColorFast250x122(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow250x122PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow250x122Power},
}

// buildMonoSlow250x122Power builds mono-slow-250x122-power: the power actions on a 1-bit slow panel.
func buildMonoSlow250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast250x122Power},
}

// buildMonoFast250x122Power builds mono-fast-250x122-power: the power actions on a 1-bit fast panel.
func buildMonoFast250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Power},
}

// buildGrayscaleSlow250x122Power builds grayscale-slow-250x122-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast250x122Power},
}

// buildGrayscaleFast250x122Power builds grayscale-fast-250x122-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow250x122Power},
}

// buildColorSlow250x122Power builds color-slow-250x122-power: the power actions on a color slow panel.
func buildColorSlow250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast250x122Power},
}

// buildColorFast250x122Power builds color-fast-250x122-power: the power actions on a color fast panel.
func buildColorFast250x122Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow250x122ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow250x122Services},
}

// buildMonoSlow250x122Services builds mono-slow-250x122-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast250x122ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast250x122Services},
}

// buildMonoFast250x122Services builds mono-fast-250x122-services: the systemd units on a 1-bit fast panel.
func buildMonoFast250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow250x122ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow250x122Services},
}

// buildGrayscaleSlow250x122Services builds grayscale-slow-250x122-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast250x122ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast250x122Services},
}

// buildGrayscaleFast250x122Services builds grayscale-fast-250x122-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow250x122ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow250x122Services},
}

// buildColorSlow250x122Services builds color-slow-250x122-services: the systemd units on a color slow panel.
func buildColorSlow250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast250x122ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast250x122Services},
}

// buildColorFast250x122Services builds color-fast-250x122-services: the systemd units on a color fast panel.
func buildColorFast250x122Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
