package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 64×128 panels (portrait, w≥64 and w<128).

// ── MonoSlow ──

var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var MonoSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast64x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var MonoFast64x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow64x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast64x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleFast64x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow64x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var ColorSlow64x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast64x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var ColorFast64x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
