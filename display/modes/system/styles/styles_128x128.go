package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 128x128 panels (square).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow128x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128},
}

var MonoSlow128x128DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128},
}

var GrayscaleSlow128x128DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast128x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128},
}

var GrayscaleFast128x128DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast128x128CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128},
}

var ColorSlow128x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow128x128CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast128x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128},
}

var ColorFast128x128DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast128x128CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
