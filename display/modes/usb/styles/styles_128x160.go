package styles

import (
	"github.com/databeast/cyberhud/display/style"
)

// USB style declarations for 128x160 panels (portrait).
// Width ≥ 128 → skeleton + minimal variant for all capability levels.

// ── MonoSlow ──

var MonoSlow128x160Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── MonoFast ──

var MonoFast128x160Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var MonoFast128x160MinimalStyle = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleSlow ──

var GrayscaleSlow128x160Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── GrayscaleFast ──

var GrayscaleFast128x160Style = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var GrayscaleFast128x160MinimalStyle = def{
	id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorSlow ──

var ColorSlow128x160Style = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorSlow128x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}

// ── ColorFast ──

var ColorFast128x160Style = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160},
	p:  Params{BuildFn: buildCompactStyle},
}

var ColorFast128x160MinimalStyle = def{
	id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "minimal"},
	p:  Params{BuildFn: buildMinimal},
}
