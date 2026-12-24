package styles

import (
	"github.com/databeast/cyberhud/displaymodes/storage/source"
	"github.com/databeast/cyberhud/display/style"
)

// Storage style declarations for 400x240 panels (landscape).

var MonoFast400x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240},
	p:  Params{BuildFn: buildMonoFast400x240},
}

func buildMonoFast400x240(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast400x240BarsStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "bars"},
	p:  Params{BuildFn: buildMonoFast400x240Bars},
}

func buildMonoFast400x240Bars(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildBarsStyle(v, ctx, d)
}

var MonoFast400x240FocusStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "focus-activity"},
	p:  Params{BuildFn: buildMonoFast400x240Focus},
}

func buildMonoFast400x240Focus(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildFocusStyle(v, ctx, d)
}

var MonoFast400x240HardwareStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "focus-hardware"},
	p:  Params{BuildFn: buildMonoFast400x240Hardware},
}

func buildMonoFast400x240Hardware(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildHardwareStyle(v, ctx, d)
}

var MonoFast400x240DevicesStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "devices"},
	p:  Params{BuildFn: buildMonoFast400x240Devices},
}

func buildMonoFast400x240Devices(v source.View, ctx style.StyleContext, d def) style.ViewData {
	return buildDevicesStyle(v, ctx, d)
}
