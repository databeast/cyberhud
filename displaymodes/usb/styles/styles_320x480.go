package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 320×480 panels (portrait, w≥240).

// ── MonoSlow ──

var MonoSlow320x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast320x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast320x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow320x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast320x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast320x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow320x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow320x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast320x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
