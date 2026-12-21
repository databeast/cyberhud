package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 122x250 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
}

var GrayscaleSlow122x250DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow122x250CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
}

var ColorSlow122x250DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow122x250CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
