package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow264x176Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
}

var MonoSlow176x264Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
}

var MonoFast176x264Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
}

var MonoFast264x176Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
}

var GrayscaleSlow264x176Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow176x264Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast264x176Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast176x264Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow264x176Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow176x264Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast264x176Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast176x264Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
