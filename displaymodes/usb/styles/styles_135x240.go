package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 135×240 panels (portrait, 128≤w<240).

// ── MonoSlow ──

var MonoSlow135x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast135x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast135x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow135x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast135x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast135x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow135x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow135x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast135x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast135x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
