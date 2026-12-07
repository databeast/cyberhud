package testwidgets

import (
	"image"
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/backdrop"
	"github.com/databeast/cyberhud/display/widgets/gradient"
)

// backdropEpoch is the instant a backdrop demo starts at. Any non-zero instant
// works; the zero time is the settled frame backdrops draw for slow panels.
var backdropEpoch = time.Unix(0, 0)

// Backdrop colors shared by the backdrop variants, at their tuned intensities.
var (
	backdropGrid    = color.RGBA{0xFF, 0xB0, 0x20, 46}
	backdropShimmer = color.RGBA{0xFF, 0xE6, 0xC8, 0x90}
	backdropFrom    = color.RGBA{0xFF, 0xB0, 0x20, 0x50}
	backdropTo      = color.RGBA{0xC0, 0x20, 0x80, 0x50}
)

// backdropRender draws one backdrop at an instant; dissolve is set on 1-bit
// panels, where the faint backdrops must draw binary pixels.
type backdropRender func(b image.Rectangle, at time.Time, dissolve bool) *widgets.Sprite

// backdropDemo renders a backdrop from the total time shown, as the frame
// instant a style would pass.
func backdropDemo(render backdropRender) func(env demoEnv) demo {
	return func(env demoEnv) demo {
		var total time.Duration
		b := image.Rectangle{Max: env.size}
		return func(elapsed time.Duration) *widgets.Sprite {
			total += elapsed
			s := render(b, backdropEpoch.Add(total), env.mono)
			if s != nil {
				s.Z = 0 // the gallery composites the demo itself
			}
			return s
		}
	}
}

// backdropEntries are the wallpaper renders, one per backdrop type.
func backdropEntries() []entry {
	stops := []gradient.ColorStop{
		{Position: 0, Color: backdropFrom},
		{Position: 1, Color: backdropTo},
	}
	return []entry{
		{
			widget: "backdrop", variant: "grid", animated: true, settle: time.Second,
			build: backdropDemo(func(b image.Rectangle, at time.Time, d bool) *widgets.Sprite {
				return backdrop.Grid(backdrop.GridConfig{Bounds: b, Spacing: 20, DriftX: 3, DriftY: 5, Color: backdropGrid, Dissolve: d}, at)
			}),
		},
		{
			widget: "backdrop", variant: "shimmer", animated: true, settle: time.Second,
			build: backdropDemo(func(b image.Rectangle, at time.Time, d bool) *widgets.Sprite {
				return backdrop.Shimmer(backdrop.ShimmerConfig{Bounds: b, Cell: 7, Density: 0.3, Color: backdropShimmer, Seed: 0x5157, Dissolve: d}, at)
			}),
		},
		{
			widget: "backdrop", variant: "gradient",
			build: backdropDemo(func(b image.Rectangle, at time.Time, d bool) *widgets.Sprite {
				return backdrop.Gradient(backdrop.GradientConfig{Bounds: b, Style: gradient.Linear, Angle: 135, Stops: stops, Dissolve: d}, at)
			}),
		},
		{
			widget: "backdrop", variant: "gradient-radial",
			build: backdropDemo(func(b image.Rectangle, at time.Time, d bool) *widgets.Sprite {
				return backdrop.Gradient(backdrop.GradientConfig{Bounds: b, Style: gradient.Radial, Stops: stops, Dissolve: d}, at)
			}),
		},
		{
			widget: "backdrop", variant: "gradient-breathe", animated: true, settle: 3 * time.Second,
			build: backdropDemo(func(b image.Rectangle, at time.Time, d bool) *widgets.Sprite {
				return backdrop.Gradient(backdrop.GradientConfig{
					Bounds: b, Style: gradient.Linear, Angle: 135, Stops: stops, Breathe: 4 * time.Second, Dissolve: d,
				}, at)
			}),
		},
	}
}
