package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoSlow128x296Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
}

var MonoSlow296x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
}

var MonoFast128x296Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
}

var MonoFast296x128Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
}

var GrayscaleSlow128x296Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow296x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast296x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast128x296Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow296x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow128x296Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast296x128Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast128x296Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
