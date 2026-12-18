package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow122x250Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
}

var MonoSlow250x122Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
}

var MonoFast122x250Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
}

var MonoFast250x122Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
}

var GrayscaleSlow122x250Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow250x122Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast250x122Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast122x250Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow250x122Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow122x250Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast250x122Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast122x250Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
