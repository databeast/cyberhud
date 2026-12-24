package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 300x400 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
}

var GrayscaleSlow300x400DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow300x400CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
}

var ColorSlow300x400DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow300x400CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
