package wallpaper

import (
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modeid"
)

// Wallpaper policy keys, in display order.
const (
	KeyType          decorations.Key = "wallpaper"
	KeyColor         decorations.Key = "wallpaper_color"
	KeyIntensity     decorations.Key = "wallpaper_intensity"
	KeyGradient      decorations.Key = "wallpaper_gradient"
	KeyGradientStyle decorations.Key = "wallpaper_gradient_style"
	KeyAngle         decorations.Key = "wallpaper_angle"
	KeyAnimate       decorations.Key = "wallpaper_animate"
)

// Name is the wallpaper decoration's name.
const Name = "wallpaper"

// globalDefault is the bottom layer: no wallpaper, and values for every other
// key so choosing a type alone gives its tuned look in the mode's accent.
func globalDefault() Settings {
	return Settings{
		Type:          None,
		Color:         decorations.Accent,
		Intensity:     100,
		GradientStyle: Linear,
		Animate:       true,
	}
}

// Decoration is the wallpaper's decoration: its keys, store, and defaults.
var Decoration = decorations.New(Name, globalDefault,
	decorations.Spec[Settings]{
		Key: KeyType, Kind: decorations.KindEnum,
		Summary: "Wallpaper type drawn beneath everything, or none.",
		Allowed: TypeNames,
		Set:     func(s *Settings, v string) { s.Type = Type(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyColor, Kind: decorations.KindEnum,
		Summary: "Wallpaper color, or accent to use the display mode's accent color.",
		Allowed: decorations.ColorNames,
		Set:     func(s *Settings, v string) { s.Color = decorations.ColorName(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyIntensity, Kind: decorations.KindInt, Min: 0, Max: 300,
		Summary: "Wallpaper strength, percent of the type's tuned intensity.",
		Set:     func(s *Settings, v string) { s.Intensity = decorations.Atoi(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyGradient, Kind: decorations.KindColorList,
		Summary: "Comma-separated colors for the gradient type, or none to fade the wallpaper color out.",
		Set:     func(s *Settings, v string) { s.Gradient = decorations.ColorList(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyGradientStyle, Kind: decorations.KindEnum,
		Summary: "Shape of the gradient type.",
		Allowed: func() []string { return []string{string(Linear), string(Radial)} },
		Set:     func(s *Settings, v string) { s.GradientStyle = GradientStyle(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyAngle, Kind: decorations.KindInt, Min: 0, Max: 359,
		Summary: "Direction of a linear gradient, degrees clockwise from 12 o'clock.",
		Set:     func(s *Settings, v string) { s.Angle = decorations.Atoi(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyAnimate, Kind: decorations.KindBool,
		Summary: "Animate the wallpaper (drift, twinkle, breathe) on fast-refresh panels.",
		Set:     func(s *Settings, v string) { s.Animate = v == "true" },
	},
)

// Resolve returns a mode's effective wallpaper on a panel; see
// decorations.Feature.Resolve.
func Resolve(modeID modeid.ID, styleDefault decorations.DefaultFunc, panel decorations.Panel) Settings {
	return Decoration.Resolve(modeID, styleDefault, panel)
}

// Register registers the wallpaper's keys with the command and policy
// plumbing. The composition root (display/modes/all) calls it.
func Register() { Decoration.Register() }

// Use is the style default for a style whose design includes a wallpaper of
// the given type. Use it as (or Merge it into) a style's Params.Decor.
func Use(t Type) decorations.Defaults {
	return Decoration.Default(decorations.Static(decorations.Values{KeyType: string(t)}))
}
