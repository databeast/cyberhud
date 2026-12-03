package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 200x200 panels (square).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow200x200Style = def{
	name: "grayscale-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
}

var GrayscaleSlow200x200DefaultStyle = def{
	name: "grayscale-slow-200x200-default",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow200x200CompactStyle = def{
	name: "grayscale-slow-200x200-compact",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildCompactStyle},
}

var ColorSlow200x200Style = def{
	name: "color-slow-200x200",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
}

var ColorSlow200x200DefaultStyle = def{
	name: "color-slow-200x200-default",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildDefaultStyle},
}

var ColorSlow200x200CompactStyle = def{
	name: "color-slow-200x200-compact",
	reqs: style.SurfaceRequirements{MinWidth: 200, MinHeight: 200, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildCompactStyle},
}
