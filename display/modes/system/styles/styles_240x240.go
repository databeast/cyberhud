package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 240x240 panels (square).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
}

var MonoSlow240x240DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow240x240CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
}

var GrayscaleSlow240x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow240x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
}

var GrayscaleFast240x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast240x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
}

var ColorSlow240x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow240x240CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
}

var ColorFast240x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast240x240CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
