package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 200x200 panels.

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoSlow200x200},
}

// buildMonoSlow200x200 builds mono-slow-200x200: the entry list on a 1-bit slow panel.
func buildMonoSlow200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
	p:  Params{BuildFn: buildMonoFast200x200},
}

// buildMonoFast200x200 builds mono-fast-200x200: the entry list on a 1-bit fast panel.
func buildMonoFast200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleSlow200x200},
}

// buildGrayscaleSlow200x200 builds grayscale-slow-200x200: the entry list on a grayscale slow panel.
func buildGrayscaleSlow200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{BuildFn: buildGrayscaleFast200x200},
}

// buildGrayscaleFast200x200 builds grayscale-fast-200x200: the entry list on a grayscale fast panel.
func buildGrayscaleFast200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildColorSlow200x200},
}

// buildColorSlow200x200 builds color-slow-200x200: the entry list on a color slow panel.
func buildColorSlow200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{BuildFn: buildColorFast200x200},
}

// buildColorFast200x200 builds color-fast-200x200: the entry list on a color fast panel.
func buildColorFast200x200(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow200x200PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow200x200Power},
}

// buildMonoSlow200x200Power builds mono-slow-200x200-power: the power actions on a 1-bit slow panel.
func buildMonoSlow200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast200x200PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast200x200Power},
}

// buildMonoFast200x200Power builds mono-fast-200x200-power: the power actions on a 1-bit fast panel.
func buildMonoFast200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow200x200PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Power},
}

// buildGrayscaleSlow200x200Power builds grayscale-slow-200x200-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast200x200PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast200x200Power},
}

// buildGrayscaleFast200x200Power builds grayscale-fast-200x200-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow200x200PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow200x200Power},
}

// buildColorSlow200x200Power builds color-slow-200x200-power: the power actions on a color slow panel.
func buildColorSlow200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast200x200PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast200x200Power},
}

// buildColorFast200x200Power builds color-fast-200x200-power: the power actions on a color fast panel.
func buildColorFast200x200Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow200x200ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow200x200Services},
}

// buildMonoSlow200x200Services builds mono-slow-200x200-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast200x200ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast200x200Services},
}

// buildMonoFast200x200Services builds mono-fast-200x200-services: the systemd units on a 1-bit fast panel.
func buildMonoFast200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow200x200ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow200x200Services},
}

// buildGrayscaleSlow200x200Services builds grayscale-slow-200x200-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast200x200ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast200x200Services},
}

// buildGrayscaleFast200x200Services builds grayscale-fast-200x200-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow200x200ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow200x200Services},
}

// buildColorSlow200x200Services builds color-slow-200x200-services: the systemd units on a color slow panel.
func buildColorSlow200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast200x200ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast200x200Services},
}

// buildColorFast200x200Services builds color-fast-200x200-services: the systemd units on a color fast panel.
func buildColorFast200x200Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
