package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle320x480 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorStyle320x240},
}

var ColorStyle480x320 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorStyle320x240},
}

var GrayscaleFast320x240 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var GrayscaleFast320x480 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var GrayscaleFast480x320 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var MonoSlow320x480Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
}

var MonoSlow480x320Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
}

var MonoFast320x480Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
}

var MonoFast480x320Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
}

var GrayscaleSlow480x320Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow320x480Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow480x320Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow320x480Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{Layout: LayoutColorSkeleton},
}
