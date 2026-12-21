package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 212x104 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
}

var GrayscaleSlow212x104DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow212x104CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
}

var ColorSlow212x104DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow212x104CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
