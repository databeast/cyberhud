package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 104x212 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
}

var GrayscaleSlow104x212DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow104x212CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
}

var ColorSlow104x212DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow104x212CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
