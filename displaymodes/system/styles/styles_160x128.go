package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 160x128 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
}

var MonoSlow160x128DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow160x128CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
}

var GrayscaleSlow160x128DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow160x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
}

var GrayscaleFast160x128DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast160x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
}

var ColorSlow160x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow160x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
}

var ColorFast160x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast160x128CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
