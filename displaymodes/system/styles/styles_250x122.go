package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 250x122 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
}

var GrayscaleSlow250x122DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow250x122CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
}

var ColorSlow250x122DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow250x122CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
