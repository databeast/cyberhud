package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 128x160 panels (portrait).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
}

var MonoSlow128x160DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
}

var GrayscaleSlow128x160DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
}

var GrayscaleFast128x160DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast128x160CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
}

var ColorSlow128x160DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow128x160CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
}

var ColorFast128x160DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast128x160CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
