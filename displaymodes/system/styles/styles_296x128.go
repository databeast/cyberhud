package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 296x128 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
}

var ColorSlow296x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow296x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
