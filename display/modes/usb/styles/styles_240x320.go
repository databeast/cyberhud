package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 240×320 panels (portrait, w≥240).

// ── MonoSlow ──

var MonoSlow240x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast240x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast240x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow240x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast240x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast240x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow240x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow240x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast240x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast240x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
