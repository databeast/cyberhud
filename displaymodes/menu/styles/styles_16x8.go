package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 16x8 panels.

var GrayscaleFast16x8Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8},
	p:  Params{BuildFn: buildGrayscaleFast16x8},
}

// buildGrayscaleFast16x8 builds grayscale-fast-16x8: the entry list on a grayscale fast panel.
func buildGrayscaleFast16x8(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast16x8PowerStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast16x8Power},
}

// buildGrayscaleFast16x8Power builds grayscale-fast-16x8-power: the power actions on a grayscale fast panel.
func buildGrayscaleFast16x8Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var GrayscaleFast16x8ServicesStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 16, H: 8, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildGrayscaleFast16x8Services},
}

// buildGrayscaleFast16x8Services builds grayscale-fast-16x8-services: the systemd units on a grayscale fast panel.
func buildGrayscaleFast16x8Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
