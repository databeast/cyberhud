package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 13x9 panels.

var ColorFast13x9Style = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9},
	p:  Params{BuildFn: buildColorFast13x9},
}

// buildColorFast13x9 builds color-fast-13x9: the entry list on a color fast panel.
func buildColorFast13x9(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast13x9PowerStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildColorFast13x9Power},
}

// buildColorFast13x9Power builds color-fast-13x9-power: the power actions on a color fast panel.
func buildColorFast13x9Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var ColorFast13x9ServicesStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 13, H: 9, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildColorFast13x9Services},
}

// buildColorFast13x9Services builds color-fast-13x9-services: the systemd units on a color fast panel.
func buildColorFast13x9Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
