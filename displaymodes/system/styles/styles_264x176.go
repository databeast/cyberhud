package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 264x176 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
}

var GrayscaleSlow264x176DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow264x176CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
}

var ColorSlow264x176DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow264x176CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
