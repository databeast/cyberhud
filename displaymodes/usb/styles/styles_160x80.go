package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 160×80 panels (landscape, 128≤w<240).

// ── MonoSlow ──

var MonoSlow160x80Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast160x80Style = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast160x80MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow160x80Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast160x80Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast160x80MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow160x80Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow160x80MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast160x80Style = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast160x80MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
