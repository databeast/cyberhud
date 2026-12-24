package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 320x480 panels.

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoSlow320x480},
}

// buildMonoSlow320x480 builds mono-slow-320x480: the entry list on a 1-bit slow panel.
func buildMonoSlow320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
	p:  Params{BuildFn: buildMonoFast320x480},
}

// buildMonoFast320x480 builds mono-fast-320x480: the entry list on a 1-bit fast panel.
func buildMonoFast320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow320x480},
}

// buildGrayscaleSlow320x480 builds grayscale-slow-320x480: the entry list on a grayscale slow panel.
func buildGrayscaleSlow320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast320x480},
}

// buildGrayscaleFast320x480 builds grayscale-fast-320x480: the entry list on a grayscale fast panel.
func buildGrayscaleFast320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildColorSlow320x480},
}

// buildColorSlow320x480 builds color-slow-320x480: the entry list on a color slow panel.
func buildColorSlow320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorFast320x480},
}

// buildColorFast320x480 builds color-fast-320x480: the entry list on a color fast panel.
func buildColorFast320x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow320x480PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow320x480Power},
}

// buildMonoSlow320x480Power builds mono-slow-320x480-power: the power actions on a 1-bit slow panel.
func buildMonoSlow320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x480PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast320x480Power},
}

// buildMonoFast320x480Power builds mono-fast-320x480-power: the power actions on a 1-bit fast panel.
func buildMonoFast320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x480PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Power},
}

// buildGrayscaleSlow320x480Power builds grayscale-slow-320x480-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast320x480Power},
}

// buildGrayscaleFast320x480Power builds grayscale-fast-320x480-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x480PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow320x480Power},
}

// buildColorSlow320x480Power builds color-slow-320x480-power: the power actions on a color slow panel.
func buildColorSlow320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast320x480Power},
}

// buildColorFast320x480Power builds color-fast-320x480-power: the power actions on a color fast panel.
func buildColorFast320x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow320x480ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow320x480Services},
}

// buildMonoSlow320x480Services builds mono-slow-320x480-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast320x480ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast320x480Services},
}

// buildMonoFast320x480Services builds mono-fast-320x480-services: the systemd units on a 1-bit fast panel.
func buildMonoFast320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow320x480ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow320x480Services},
}

// buildGrayscaleSlow320x480Services builds grayscale-slow-320x480-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast320x480ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast320x480Services},
}

// buildGrayscaleFast320x480Services builds grayscale-fast-320x480-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow320x480ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow320x480Services},
}

// buildColorSlow320x480Services builds color-slow-320x480-services: the systemd units on a color slow panel.
func buildColorSlow320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast320x480ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast320x480Services},
}

// buildColorFast320x480Services builds color-fast-320x480-services: the systemd units on a color fast panel.
func buildColorFast320x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
