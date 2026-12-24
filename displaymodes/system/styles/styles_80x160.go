package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 80x160 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
}

var MonoSlow80x160DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow80x160CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
}

var GrayscaleSlow80x160DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow80x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
}

var GrayscaleFast80x160DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast80x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
}

var ColorSlow80x160DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow80x160CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
}

var ColorFast80x160DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast80x160CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
