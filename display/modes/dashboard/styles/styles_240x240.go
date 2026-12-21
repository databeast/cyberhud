package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle240x240 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildColorStyle240x240},
}

var GrayscaleFast240x240 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var MonoSlow240x240Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
}

var MonoFast240x240Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
}

var GrayscaleSlow240x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow240x240Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{Layout: LayoutColorSkeleton},
}
