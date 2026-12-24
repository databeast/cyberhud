package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 800x480 panels.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480},
}

// buildMonoSlow800x480 builds mono-slow-800x480: the entry list on a 1-bit slow panel.
func buildMonoSlow800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

// buildMonoFast800x480 builds mono-fast-800x480: the entry list on a 1-bit fast panel.
func buildMonoFast800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleSlow800x480},
}

// buildGrayscaleSlow800x480 builds grayscale-slow-800x480: the entry list on a grayscale slow panel.
func buildGrayscaleSlow800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast800x480},
}

// buildGrayscaleFast800x480 builds grayscale-fast-800x480: the entry list on a grayscale fast panel.
func buildGrayscaleFast800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildColorSlow800x480},
}

// buildColorSlow800x480 builds color-slow-800x480: the entry list on a color slow panel.
func buildColorSlow800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorFast800x480},
}

// buildColorFast800x480 builds color-fast-800x480: the entry list on a color fast panel.
func buildColorFast800x480(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow800x480PowerStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoSlow800x480Power},
}

// buildMonoSlow800x480Power builds mono-slow-800x480-power: the power actions on a 1-bit slow panel.
func buildMonoSlow800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast800x480Power},
}

// buildMonoFast800x480Power builds mono-fast-800x480-power: the power actions on a 1-bit fast panel.
func buildMonoFast800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Power},
}

// buildGrayscaleSlow800x480Power builds grayscale-slow-800x480-power: the power actions on a grayscale slow panel.
func buildGrayscaleSlow800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast800x480Power},
}

// buildGrayscaleFast800x480Power builds grayscale-fast-800x480-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480PowerStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorSlow800x480Power},
}

// buildColorSlow800x480Power builds color-slow-800x480-power: the power actions on a color slow panel.
func buildColorSlow800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast800x480Power},
}

// buildColorFast800x480Power builds color-fast-800x480-power: the power actions on a color fast panel.
func buildColorFast800x480Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoSlow800x480ServicesStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoSlow800x480Services},
}

// buildMonoSlow800x480Services builds mono-slow-800x480-services: the systemd units on a 1-bit slow panel.
func buildMonoSlow800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast800x480ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast800x480Services},
}

// buildMonoFast800x480Services builds mono-fast-800x480-services: the systemd units on a 1-bit fast panel.
func buildMonoFast800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleSlow800x480ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleSlow800x480Services},
}

// buildGrayscaleSlow800x480Services builds grayscale-slow-800x480-services: the systemd units on a grayscale slow panel.
func buildGrayscaleSlow800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast800x480ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast800x480Services},
}

// buildGrayscaleFast800x480Services builds grayscale-fast-800x480-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorSlow800x480ServicesStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorSlow800x480Services},
}

// buildColorSlow800x480Services builds color-slow-800x480-services: the systemd units on a color slow panel.
func buildColorSlow800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast800x480ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast800x480Services},
}

// buildColorFast800x480Services builds color-fast-800x480-services: the systemd units on a color fast panel.
func buildColorFast800x480Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
