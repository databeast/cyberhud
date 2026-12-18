package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 480x320 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
}

var MonoSlow480x320DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow480x320CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
}

var GrayscaleSlow480x320DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow480x320CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
}

var GrayscaleFast480x320DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast480x320CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
}

var ColorSlow480x320DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow480x320CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
}

var ColorFast480x320DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast480x320CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
