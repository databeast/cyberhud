package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 240×240 panels (square, w≥240).

// ── MonoSlow ──

var MonoSlow240x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast240x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast240x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow240x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast240x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast240x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow240x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow240x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast240x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast240x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
