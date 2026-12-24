package styles

import "github.com/databeast/cyberhud/display/style"

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var MonoStyle32x128 = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMonoStyle32x128},
}

var MonoStyle128x32 = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoStyle128x32},
}

var MonoSlow128x32Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoSlow32x128Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var GrayscaleSlow128x32Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow32x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast32x128Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleFast128x32Style = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow32x128Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow128x32Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorFast32x128Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
	p:  Params{Layout: LayoutColorFastSkeleton},
}

var ColorFast128x32Style = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 32},
	p:  Params{Layout: LayoutColorFastSkeleton},
}
