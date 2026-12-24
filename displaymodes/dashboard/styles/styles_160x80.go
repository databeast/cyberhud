package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle80x160 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{Layout: LayoutCompactPortrait},
}

var GrayscaleFast80x160 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

var GrayscaleFast160x80 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildGrayscaleFast80x160},
}

var ColorStyle160x80 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildColorStyle160x80},
}

var MonoSlow160x80Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
}

var MonoSlow80x160Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
}

var MonoFast160x80Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
}

var MonoFast80x160Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
}

var GrayscaleSlow80x160Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow160x80Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow80x160Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow160x80Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{Layout: LayoutColorSkeleton},
}
