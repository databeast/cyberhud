package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 176x264 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
}

var GrayscaleSlow176x264DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow176x264CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
}

var ColorSlow176x264DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow176x264CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
