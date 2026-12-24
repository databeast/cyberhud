package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 320x240 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
}

var MonoSlow320x240DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow320x240CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
}

var GrayscaleSlow320x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow320x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
}

var GrayscaleFast320x240DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast320x240CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
}

var ColorSlow320x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow320x240CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
}

var ColorFast320x240DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast320x240CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
