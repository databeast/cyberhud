package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 250×122 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow250x122MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast250x122Style = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast250x122MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow250x122Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow250x122MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast250x122Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast250x122MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow250x122Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow250x122MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast250x122Style = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast250x122MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
