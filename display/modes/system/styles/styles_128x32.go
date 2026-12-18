package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 128x32 panels (tiny).
// Variant set: skeleton (adaptiveBuild) + compact only.

var MonoSlow128x32Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32},
}

var MonoSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
}

var MonoFast128x32CompactStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x32Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32},
}

var GrayscaleSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x32Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32},
}

var ColorSlow128x32CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
