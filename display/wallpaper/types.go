package wallpaper

import (
	"image"
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/backdrop"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// Tuning for the built-in types. Each type has one look, tuned in the systemd
// mode where it first appeared; wallpaper_intensity scales its strength.
const (
	gridSpacing   = 20
	gridDriftX    = 3
	gridDriftY    = 5
	gridAlpha     = 46
	shimmerCell   = 7
	shimmerAlpha  = 0x90
	shimmerSeed   = 0x5157
	gradientAlpha = 0x50
	breathePeriod = 6 * time.Second
	// The horizon is a scene, not a texture, so it is drawn stronger than the
	// grid; its floor rolls about one row a second.
	horizonGridAlpha = 0x80
	horizonSunAlpha  = 0x88
	horizonSpeed     = 0.8
)

const shimmerDensity = 0.3

// warmWhite is the shimmer's own color in the grid-shimmer combination, so
// the motes read as light against a grid drawn in the wallpaper color.
var warmWhite = color.RGBA{0xFF, 0xE6, 0xC8, 0xFF}

// sunGold is the crown of the horizon's sun; it shades down to the wallpaper
// color at the horizon.
var sunGold = color.RGBA{0xFF, 0xD8, 0x60, 0xFF}

func init() {
	RegisterType("grid", gridLayer)
	RegisterType("shimmer", shimmerLayer(nil))
	RegisterType("gradient", gradientLayer)
	RegisterType("horizon", horizonLayer)
	// Virtual types: several renders under one name.
	RegisterType("grid-shimmer", gridLayer, shimmerLayer(&warmWhite))
}

func bounds(f Frame) image.Rectangle {
	return image.Rect(0, 0, f.Panel.Width, f.Panel.Height)
}

// scaled is a tuned alpha scaled by wallpaper_intensity, capped at opaque.
func scaled(alpha int, f Frame) uint8 {
	a := alpha * f.Settings.Intensity / 100
	if a > 255 {
		a = 255
	}
	if a < 0 {
		a = 0
	}
	return uint8(a)
}

func withAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

// gridLayer is the drifting grid, in the wallpaper color.
func gridLayer(f Frame) *widgets.Sprite {
	return backdrop.Grid(backdrop.GridConfig{
		Bounds:   bounds(f),
		Spacing:  gridSpacing,
		DriftX:   gridDriftX,
		DriftY:   gridDriftY,
		Color:    withAlpha(f.Color, scaled(gridAlpha, f)),
		Dissolve: f.Dissolve,
	}, f.At)
}

// horizonLayer is the retro-futurist horizon: a rolling perspective floor in
// the wallpaper color under a striped sun shading from gold to it. Mono panels
// get the floor alone: a dithered disc behind text reads as noise.
func horizonLayer(f Frame) *widgets.Sprite {
	cfg := backdrop.HorizonConfig{
		Bounds:   bounds(f),
		Grid:     withAlpha(f.Color, scaled(horizonGridAlpha, f)),
		Speed:    horizonSpeed,
		Dissolve: f.Dissolve,
	}
	if !f.Panel.Mono {
		cfg.SunTop = withAlpha(sunGold, scaled(horizonSunAlpha, f))
		cfg.SunBottom = withAlpha(f.Color, scaled(horizonSunAlpha, f))
	}
	return backdrop.Horizon(cfg, f.At)
}

// shimmerLayer is the twinkling motes, in fixed (when non-nil) or the
// wallpaper color. Never on a slow panel: a frozen noise field reads as dirt.
func shimmerLayer(fixed *color.RGBA) Render {
	return func(f Frame) *widgets.Sprite {
		if !f.Panel.Fast {
			return nil
		}
		c := f.Color
		if fixed != nil && !f.Panel.Mono {
			c = *fixed
		}
		return backdrop.Shimmer(backdrop.ShimmerConfig{
			Bounds:   bounds(f),
			Cell:     shimmerCell,
			Density:  shimmerDensity,
			Color:    withAlpha(c, scaled(shimmerAlpha, f)),
			Dissolve: f.Dissolve,
			Seed:     shimmerSeed,
		}, f.At)
	}
}

// gradientLayer is the gradient: wallpaper_gradient's colors, or the
// wallpaper color fading out when none are set. It breathes when animated.
func gradientLayer(f Frame) *widgets.Sprite {
	a := scaled(gradientAlpha, f)
	var stops []gradient.ColorStop
	if names := f.Settings.Gradient; len(names) >= 2 && !f.Panel.Mono {
		last := float64(len(names) - 1)
		for i, n := range names {
			stops = append(stops, gradient.ColorStop{
				Position: float64(i) / last,
				Color:    withAlpha(decorations.ResolveColor(n, f.Accent), a),
			})
		}
	} else {
		stops = []gradient.ColorStop{
			{Position: 0, Color: withAlpha(f.Color, a)},
			{Position: 1, Color: withAlpha(f.Color, 0)},
		}
	}
	style := gradient.Linear
	if f.Settings.GradientStyle == Radial {
		style = gradient.Radial
	}
	cfg := backdrop.GradientConfig{
		Bounds:   bounds(f),
		Style:    style,
		Angle:    float64(f.Settings.Angle),
		Stops:    stops,
		Dissolve: f.Dissolve,
	}
	if !f.At.IsZero() {
		cfg.Breathe = breathePeriod
	}
	return backdrop.Gradient(cfg, f.At)
}
