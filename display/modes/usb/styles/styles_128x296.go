package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// USB style declarations for 128x296 panels (portrait e-ink).
// Width ≥ 128 → skeleton + minimal variant for all capability levels.

// ── MonoSlow ──

var MonoSlow128x296Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow128x296MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast128x296Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast128x296MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow128x296Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x296MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast128x296Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast128x296MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow128x296Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x296MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast128x296Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast128x296MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
