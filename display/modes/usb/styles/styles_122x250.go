package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 122×250 panels (portrait, w≥64 and w<128).

// ── MonoSlow ──

var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var MonoSlow122x250MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast122x250Style = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var MonoFast122x250MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow122x250Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleSlow122x250MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast122x250Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleFast122x250MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow122x250Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var ColorSlow122x250MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast122x250Style = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250},
	p:  Params{BuildFn: buildMinimal},
}

var ColorFast122x250MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
