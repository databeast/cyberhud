package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 168x144 panels (landscape).

var MonoFast168x144Style = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144},
	p:  Params{BuildFn: buildMonoFast168x144},
}

func buildMonoFast168x144(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast168x144BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast168x144Bars},
}

func buildMonoFast168x144Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast168x144FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast168x144Focus},
}

func buildMonoFast168x144Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast168x144HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast168x144Hardware},
}

func buildMonoFast168x144Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast168x144DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 168, H: 144, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast168x144Devices},
}

func buildMonoFast168x144Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
