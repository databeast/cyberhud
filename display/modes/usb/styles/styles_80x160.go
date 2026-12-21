package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 80×160 panels (portrait, w≥64 and w<128).

// ── MonoSlow ──

var MonoSlow80x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var MonoSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast80x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var MonoFast80x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow80x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast80x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleFast80x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow80x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var ColorSlow80x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast80x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160},
	p:  Params{BuildFn: buildMinimal},
}

var ColorFast80x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
