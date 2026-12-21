package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 200×200 panels (square).

// ── MonoSlow ──

var MonoSlow200x200Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow200x200MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast200x200Style = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast200x200MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow200x200Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow200x200MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast200x200Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast200x200MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow200x200Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow200x200MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast200x200Style = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast200x200MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
