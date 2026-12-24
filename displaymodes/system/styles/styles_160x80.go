package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 160x80 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
}

var MonoSlow160x80DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
}

var GrayscaleSlow160x80DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
}

var GrayscaleFast160x80DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast160x80CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
}

var ColorSlow160x80DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow160x80CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
}

var ColorFast160x80DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast160x80CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
