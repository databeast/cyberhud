package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 168x144 panels.

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

// buildMonoFast168x144 builds mono-fast-168x144: the entry list on a 1-bit fast panel.
func buildMonoFast168x144(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast168x144PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast168x144Power},
}

// buildMonoFast168x144Power builds mono-fast-168x144-power: the power actions on a 1-bit fast panel.
func buildMonoFast168x144Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast168x144ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast168x144Services},
}

// buildMonoFast168x144Services builds mono-fast-168x144-services: the systemd units on a 1-bit fast panel.
func buildMonoFast168x144Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
