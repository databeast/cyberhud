package styles

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
)

// Menu style declarations for 400x240 panels.

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

// buildMonoFast400x240 builds mono-fast-400x240: the entry list on a 1-bit fast panel.
func buildMonoFast400x240(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast400x240PowerStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: source.PowerSubstyle},
	p:  Params{BuildFn: buildMonoFast400x240Power},
}

// buildMonoFast400x240Power builds mono-fast-400x240-power: the power actions on a 1-bit fast panel.
func buildMonoFast400x240Power(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}

var MonoFast400x240ServicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: source.ServicesSubstyle},
	p:  Params{BuildFn: buildMonoFast400x240Services},
}

// buildMonoFast400x240Services builds mono-fast-400x240-services: the systemd units on a 1-bit fast panel.
func buildMonoFast400x240Services(snap source.MenuSnapshot, ctx style.StyleContext, d def) style.ViewData {
	vd := listBuild(snap, ctx, d)
	// Per-style additions go here.
	return vd
}
