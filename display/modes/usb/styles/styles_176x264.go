package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 176×264 panels (portrait, 128≤w<240).

// ── MonoSlow ──

var MonoSlow176x264Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow176x264MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast176x264Style = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast176x264MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow176x264Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow176x264MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast176x264Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast176x264MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow176x264Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow176x264MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast176x264Style = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast176x264MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
