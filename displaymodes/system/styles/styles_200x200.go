package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 200x200 panels (square).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
}

var GrayscaleSlow200x200DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow200x200CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
}

var ColorSlow200x200DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow200x200CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
