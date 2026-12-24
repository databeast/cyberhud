package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 15x7 panels.

var GrayscaleFast15x7Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7},
	p:  Params{BuildFn: buildGrayscaleFast15x7},
}

// buildGrayscaleFast15x7 builds grayscale-fast-15x7: the entry list on a grayscale fast panel.
func buildGrayscaleFast15x7(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast15x7PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast15x7Power},
}

// buildGrayscaleFast15x7Power builds grayscale-fast-15x7-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast15x7Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast15x7ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 15, H: 7, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast15x7Services},
}

// buildGrayscaleFast15x7Services builds grayscale-fast-15x7-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast15x7Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
