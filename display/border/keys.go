package border

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/widgets/borderframe"
)

// Border policy keys, in display order.
const (
	KeyEnabled   decorations.Key = "border"
	KeyLayer     decorations.Key = "border_layer"
	KeyTheme     decorations.Key = "border_theme"
	KeyColor     decorations.Key = "border_color"
	KeyGradient  decorations.Key = "border_gradient"
	KeyGlow      decorations.Key = "border_glow"
	KeyInner     decorations.Key = "border_inner"
	KeyAccents   decorations.Key = "border_accents"
	KeyNotches   decorations.Key = "border_notches"
	KeyAnimation decorations.Key = "border_animation"
)

// Name is the border decoration's name.
const Name = "border"

// Decoration is the border frame's decoration: its keys, store, and defaults.
var Decoration = decorations.New(Name, globalDefault,
	decorations.Spec[Settings]{
		Key: KeyEnabled, Kind: decorations.KindBool,
		Summary: "Show the border frame.",
		Set:     func(s *Settings, v string) { s.Enabled = v == "true" },
	},
	decorations.Spec[Settings]{
		Key: KeyLayer, Kind: decorations.KindEnum,
		Summary: "Draw the border beneath everything (background) or above everything (foreground).",
		Allowed: func() []string { return []string{string(Background), string(Foreground)} },
		Set:     func(s *Settings, v string) { s.Layer = Layer(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyTheme, Kind: decorations.KindEnum,
		Summary: "Border tile theme.",
		Allowed: borderframe.ThemeNames,
		Set:     func(s *Settings, v string) { s.Theme = v },
	},
	decorations.Spec[Settings]{
		Key: KeyColor, Kind: decorations.KindEnum,
		Summary: "Border color, or accent to use the display mode's accent color.",
		Allowed: decorations.ColorNames,
		Set:     func(s *Settings, v string) { s.Color = decorations.ColorName(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyGradient, Kind: decorations.KindColorList,
		Summary: "Comma-separated colors swept around the frame (overrides border_color), or none.",
		Allowed: decorations.ColorNames,
		Set:     func(s *Settings, v string) { s.Gradient = decorations.ColorList(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyGlow, Kind: decorations.KindInt, Min: 0, Max: 32,
		Summary: "Glow radius in pixels (0 = off).",
		Set:     func(s *Settings, v string) { s.Glow = decorations.Atoi(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyInner, Kind: decorations.KindBool,
		Summary: "Draw a second border inset inside the first.",
		Set:     func(s *Settings, v string) { s.Inner = v == "true" },
	},
	decorations.Spec[Settings]{
		Key: KeyAccents, Kind: decorations.KindBool,
		Summary: "Draw accent tiles at the corners.",
		Set:     func(s *Settings, v string) { s.Accents = v == "true" },
	},
	decorations.Spec[Settings]{
		Key: KeyNotches, Kind: decorations.KindInt, Min: 0, Max: 64,
		Summary: "Pixels between ticker notches along the frame (0 = off).",
		Set:     func(s *Settings, v string) { s.Notches = decorations.Atoi(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyAnimation, Kind: decorations.KindEnum,
		Summary: "Border animation on fast-refresh panels.",
		Allowed: func() []string {
			return []string{string(AnimNone), string(AnimPulse), string(AnimScan), string(AnimFlash), string(AnimReveal)}
		},
		Set: func(s *Settings, v string) { s.Animation = Animation(v) },
	},
)
