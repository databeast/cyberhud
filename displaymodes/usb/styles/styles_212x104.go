package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 212×104 panels (landscape).

// ── MonoSlow ──

var MonoSlow212x104Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow212x104MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast212x104Style = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast212x104MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow212x104Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow212x104MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast212x104Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast212x104MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow212x104Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow212x104MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast212x104Style = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast212x104MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
