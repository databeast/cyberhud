package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 135x240 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
}

var MonoSlow135x240DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
}

var GrayscaleSlow135x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
}

var GrayscaleFast135x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast135x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
}

var ColorSlow135x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow135x240CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
}

var ColorFast135x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast135x240CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
