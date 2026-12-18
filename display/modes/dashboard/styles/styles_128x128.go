package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var ColorStyle128x128 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
	p:  Params{Layout: LayoutCompactLandscape},
}

var GrayscaleFast128x128 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
	p:  Params{BuildFn: buildGrayscaleFast128x128},
}

var MonoStyle128x128 = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 128},
	p:  Params{BuildFn: buildMonoStyle128x128},
}

var MonoSlow128x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
}

var GrayscaleSlow128x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow128x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
	p:  Params{Layout: LayoutColorSkeleton},
}
