package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 240x320 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
}

var MonoSlow240x320DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow240x320CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
}

var GrayscaleSlow240x320DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow240x320CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
}

var GrayscaleFast240x320DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast240x320CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
}

var ColorSlow240x320DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow240x320CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
}

var ColorFast240x320DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast240x320CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
