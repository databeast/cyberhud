package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 300×400 panels (portrait, w≥240).

// ── MonoSlow ──

var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow300x400MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast300x400Style = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast300x400MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow300x400Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow300x400MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast300x400Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast300x400MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow300x400Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow300x400MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast300x400Style = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast300x400MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
