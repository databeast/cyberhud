package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow104x212Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
}

var MonoSlow212x104Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
}

var MonoFast104x212Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
}

var MonoFast212x104Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
}

var GrayscaleSlow104x212Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow212x104Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast212x104Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast104x212Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow212x104Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow104x212Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast212x104Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast104x212Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
