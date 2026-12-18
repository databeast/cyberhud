package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle135x240 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildColorStyle135x240},
}

var ColorStyle240x135 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildColorStyle160x128},
}

var GrayscaleFast240x135 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var GrayscaleFast135x240 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var MonoSlow240x135Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
}

var MonoSlow135x240Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
}

var MonoFast240x135Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
}

var MonoFast135x240Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
}

var GrayscaleSlow135x240Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow240x135Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow135x240Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow240x135Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{Layout: LayoutColorSkeleton},
}
