package styles

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/style"
)

// Dashboard style declarations for this resolution family.
//
// Each entry is a hand-tweakable declaration over the core layouts in core.go:
// adjust its Params layout selector or attach a bespoke BuildFn to tune the
// dashboard's look for this specific display.

var GrayscaleFast800x480 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var MonoSlow800x480Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoSlow800x480Style, Decor: border.On("sharp")},
}

var GrayscaleFast480x800 = styleDef{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
	p:  Params{BuildFn: buildGrayscaleFast240x135},
}

var MonoSlow480x800Style = styleDef{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 800},
}

var ColorStyle480x800 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
	p:  Params{BuildFn: buildColorHero, Decor: border.OnInAccent("sharp")},
}

var ColorStyle800x480 = styleDef{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildColorHero, Decor: border.OnInAccent("sharp")},
}

var MonoFast480x800Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 800},
}

var MonoFast800x480Style = styleDef{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
}

var GrayscaleSlow800x480Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var GrayscaleSlow480x800Style = styleDef{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
	p:  Params{Layout: LayoutGrayscaleDashboard},
}

var ColorSlow800x480Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{Layout: LayoutColorSkeleton},
}

var ColorSlow480x800Style = styleDef{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
	p:  Params{Layout: LayoutColorSkeleton},
}
