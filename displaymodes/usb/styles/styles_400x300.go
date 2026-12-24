package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 400×300 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow400x300MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast400x300Style = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast400x300MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow400x300Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow400x300MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast400x300Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast400x300MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow400x300Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow400x300MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast400x300Style = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast400x300MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 400, H: 300, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
