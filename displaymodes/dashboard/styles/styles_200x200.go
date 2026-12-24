package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow200x200Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
}

var MonoFast200x200Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
}

var GrayscaleSlow200x200Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast200x200Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow200x200Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast200x200Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
