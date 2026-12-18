package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 320×240 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow320x240Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast320x240MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast320x240Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast320x240MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow320x240Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow320x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast320x240MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
