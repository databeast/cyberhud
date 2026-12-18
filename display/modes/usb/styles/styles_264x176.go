package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 264×176 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow264x176Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow264x176MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast264x176Style = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast264x176MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow264x176Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow264x176MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast264x176Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast264x176MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow264x176Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow264x176MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast264x176Style = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast264x176MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
