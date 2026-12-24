package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow300x400Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
}

var MonoSlow400x300Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
}

var MonoFast300x400Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
}

var MonoFast400x300Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
}

var GrayscaleSlow400x300Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow300x400Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast400x300Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast300x400Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow400x300Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow300x400Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast400x300Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast300x400Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
