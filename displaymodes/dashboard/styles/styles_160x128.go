package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle128x160 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{Layout: LayoutCompactLandscape},
}

var GrayscaleFast128x160 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

var GrayscaleFast160x128 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x160},
}

var ColorStyle160x128 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildColorStyle160x128},
}

var MonoSlow128x160Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
}

var MonoSlow160x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
}

var MonoFast128x160Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
}

var MonoFast160x128Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
}

var GrayscaleSlow160x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow128x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow160x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow128x160Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{Layout: LayoutColorSkeleton},
}
