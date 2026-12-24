package styles

import "github.com/databeast/cyberhud/display/style"

// USB style declarations for 480×320 panels (landscape, w≥240).

// ── MonoSlow ──

var MonoSlow480x320Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast480x320Style = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var MonoFast480x320MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow480x320Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast480x320Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var GrayscaleFast480x320MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow480x320Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorSlow480x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildFullStyle},
}

var ColorFast480x320MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
