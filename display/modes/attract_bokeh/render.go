package attract_bokeh

import (
	"image"
	"log"

	"github.com/databeast/cyberhud/display/frameclock"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_bokeh/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets"
)

// State is one bokeh effect's per-instance state: its frame clock and count,
// and its circles. Each mode instance owns one, so regions running the mode
// animate independently. The zero value is ready to use.
type State struct {
	displaymodes.Animation
	field source.Field
}

// BuildView produces a complete bokeh frame as style.ViewData.
func (s *State) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		log.Fatal("Could not find hints")
		return style.ViewData{}
	}
	p := GetPolicy()

	panelWidth := hints.PixelWidth
	panelHeight := hints.PixelHeight
	p = tunePolicyForUltraLowRes(p, panelWidth, panelHeight)

	// The drift speed policy drives the region clock, so elapsed below is
	// already at the configured speed.
	s.ApplySpeed(frameclock.Speed(p.Speed))

	// Resolve panel type from best-fit style.
	isMono, isSlow := resolvePanelType(hints)
	// Slow path: static frozen frame.
	if isSlow {
		return source.RenderStillBokehPicture(panelWidth, panelHeight, p, bokehRegistry.BestFitCapability(hints, "attract_bokeh") == style.ColorSlow)
	}

	elapsed := s.Step(maxTickElapsed)

	// Initialize or reinitialize circles if panel dimensions changed.
	s.field.Ensure(panelWidth, panelHeight, p, s.Clock().Now().UnixNano())

	// Advance circles.
	s.field.Advance(elapsed, panelWidth, panelHeight)

	// Render circles to image.
	img := s.field.Render(panelWidth, panelHeight, p, isMono)

	// Construct bridge and StyleContext per architecture.
	ctx := style.NewStyleContext(hints)

	snap := source.BokehFrame{Slow: isSlow}
	st := bokehRegistry.Lookup(bokehRegistry.BestFitName(hints, "attract_bokeh"))
	vd := st.Build(snap, p, ctx.WithFrameTime(s.Clock().Now()))

	vd.Sprites = []widgets.Sprite{
		{
			Image:    img,
			Position: image.Point{},
			Bounds:   image.Rect(0, 0, panelWidth, panelHeight),
			Label:    "bokeh-circles",
		},
	}

	vd.StyleReport = style.StyleReport{Name: bokehRegistry.BestFitName(hints, "attract_bokeh"), Reason: "fitness"}

	return vd
}

// RenderCacheKey returns a change-detection string for the display runtime.
func (s *State) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(s.Frames(), GetPolicy().Fingerprint())
}

func tunePolicyForUltraLowRes(p source.Policy, panelWidth, panelHeight int) source.Policy {
	longEdge, shortEdge := panelWidth, panelHeight
	if panelHeight > panelWidth {
		longEdge, shortEdge = panelHeight, panelWidth
	}
	if longEdge > 16 || shortEdge > 8 {
		return p
	}
	if p.Density > 0.2 {
		p.Density = 0.2
	}
	if p.SizeVariance > 0.35 {
		p.SizeVariance = 0.35
	}
	if p.Saturation > 0.6 {
		p.Saturation = 0.6
	}
	if p.Speed > 0.85 {
		p.Speed = 0.85
	}
	return p
}
