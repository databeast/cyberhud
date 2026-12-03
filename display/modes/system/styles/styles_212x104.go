package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 212x104 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow212x104Style = def{
	name: "grayscale-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
}

var GrayscaleSlow212x104DefaultStyle = def{
	name: "grayscale-slow-212x104-default",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow212x104CompactStyle = def{
	name: "grayscale-slow-212x104-compact",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.GrayscaleSlow},
	p:    Params{BuildFn: buildCompactStyle},
}

var ColorSlow212x104Style = def{
	name: "color-slow-212x104",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
}

var ColorSlow212x104DefaultStyle = def{
	name: "color-slow-212x104-default",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildDefaultStyle},
}

var ColorSlow212x104CompactStyle = def{
	name: "color-slow-212x104-compact",
	reqs: style.SurfaceRequirements{MinWidth: 212, MinHeight: 104, Capability: style.ColorSlow},
	p:    Params{BuildFn: buildCompactStyle},
}
