package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 64x128 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
}

var MonoSlow64x128DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow64x128CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
}

var MonoFast64x128DefaultStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoFast64x128CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
}

var GrayscaleSlow64x128DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow64x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
}

var ColorSlow64x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow64x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
