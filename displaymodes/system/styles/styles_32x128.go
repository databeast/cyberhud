package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 32x128 panels (tiny).
// Variant set: skeleton (adaptiveBuild) + compact only.

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
}

var MonoSlow32x128CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
}

var MonoFast32x128CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
}

var GrayscaleSlow32x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
}

var ColorSlow32x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
