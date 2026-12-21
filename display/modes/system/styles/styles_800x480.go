package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// System style declarations for 800x480 panels (landscape).
// Variant set: skeleton (adaptiveBuild) + default, compact.

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
}

var MonoSlow800x480DefaultStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var MonoSlow800x480CompactStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
}

var GrayscaleSlow800x480DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleSlow800x480CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
}

var GrayscaleFast800x480DefaultStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var GrayscaleFast800x480CompactStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
}

var ColorSlow800x480DefaultStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorSlow800x480CompactStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
}

var ColorFast800x480DefaultStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "default"},
	p:  Params{BuildFn: buildDefaultStyle},
}

var ColorFast800x480CompactStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "compact"},
	p:  Params{BuildFn: buildCompactStyle},
}
