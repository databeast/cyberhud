package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 104×212 panels (portrait, w≥64 and w<128).

// ── MonoSlow ──

var MonoSlow104x212Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var MonoSlow104x212MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast104x212Style = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var MonoFast104x212MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow104x212Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleSlow104x212MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast104x212Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleFast104x212MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow104x212Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var ColorSlow104x212MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast104x212Style = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212},
	p:  Params{BuildFn: buildMinimal},
}

var ColorFast104x212MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
