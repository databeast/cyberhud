package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 128x296 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
}

var GrayscaleSlow128x296DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow128x296CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
}

var ColorSlow128x296DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow128x296CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
