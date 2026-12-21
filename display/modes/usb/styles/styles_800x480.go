package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 800×480 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow800x480Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast800x480MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow800x480Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast800x480Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast800x480MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow800x480Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow800x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast800x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast800x480MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
