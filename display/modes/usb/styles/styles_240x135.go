package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 240×135 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow240x135Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast240x135Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast240x135MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow240x135Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast240x135Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast240x135MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow240x135Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow240x135MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast240x135Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast240x135MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
