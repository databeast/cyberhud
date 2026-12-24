package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// USB style declarations for 32x128 panels (portrait narrow strip).
// Width < 64 → skeleton + minimal variant only.

// ── MonoSlow ──

var MonoSlow32x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var MonoSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast32x128Style = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var MonoFast32x128MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow32x128Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast32x128Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var GrayscaleFast32x128MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow32x128Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var ColorSlow32x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast32x128Style = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128},
	p:  Params{BuildFn: buildMinimal},
}

var ColorFast32x128MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
