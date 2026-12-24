package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 160×128 panels (landscape, 128≤w<240).

// ── MonoSlow ──

var MonoSlow160x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow160x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast160x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast160x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow160x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow160x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast160x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast160x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow160x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow160x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast160x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast160x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
