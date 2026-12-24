package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoStyle64x128 = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoStyle64x128},
}

var MonoStyle128x64 = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoStyle64x128},
}

var MonoSlow128x64Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 64},
}

var MonoSlow64x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
}

var GrayscaleSlow128x64Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow64x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast64x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast128x64Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow64x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow128x64Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 64},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast64x128Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast128x64Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 64},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
