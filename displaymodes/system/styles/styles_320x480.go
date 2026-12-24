package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 320x480 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
}

var MonoSlow320x480DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow320x480CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
}

var GrayscaleSlow320x480DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow320x480CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
}

var GrayscaleFast320x480DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast320x480CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
}

var ColorSlow320x480DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow320x480CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
}

var ColorFast320x480DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast320x480CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
