package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 400x300 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
}

var GrayscaleSlow400x300DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow400x300CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
}

var ColorSlow400x300DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow400x300CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
