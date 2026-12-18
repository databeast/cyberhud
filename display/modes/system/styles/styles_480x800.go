package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 480x800 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var GrayscaleSlow480x800Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800},
}

var GrayscaleSlow480x800DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow480x800CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast480x800Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800},
}

var GrayscaleFast480x800DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast480x800CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow480x800Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800},
}

var ColorSlow480x800DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow480x800CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast480x800Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800},
}

var ColorFast480x800DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast480x800CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
