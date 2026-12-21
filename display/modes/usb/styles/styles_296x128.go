package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 296×128 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow296x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow296x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast296x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast296x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow296x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow296x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast296x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast296x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow296x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow296x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast296x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast296x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
