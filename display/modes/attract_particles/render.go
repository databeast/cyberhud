package attract_particles

import (
	"fmt"
	"image"

	"github.com/databeast/cyberhud/display/frameclock"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_particles/source"
	"github.com/databeast/cyberhud/display/modes/attract_particles/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
)

// State is one particles effect's per-instance state: its frame clock and
// count, and its swarm. Each mode instance owns one, so regions running the
// mode animate independently. The zero value is ready to use.
type State struct {
	displaymodes.Animation
	swarm source.Swarm
}

// BuildView produces a complete particles frame as style.ViewData.
func (s *State) BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	panelWidth := hints.PixelWidth
	panelHeight := hints.PixelHeight
	p = tunePolicyForUltraLowRes(p, panelWidth, panelHeight)

	// The speed policy drives the region clock, so elapsed below is already
	// at the configured speed.
	s.ApplySpeed(frameclock.Speed(p.Speed))

	// Resolve panel type from best-fit style.
	isMono, isSlow := resolvePanelType(hints)

	// Slow path: produce a static frozen frame.
	if isSlow {
		vd := styles.BuildStillView(panelWidth, panelHeight, p, isMono)
		vd.StyleReport = style.StyleReport{Name: particlesRegistry.BestFitName(hints, "attract_particles"), Reason: "fitness"}
		return vd
	}

	elapsed := s.Step(maxTickElapsed)

	// Initialize or resize particle array.
	s.swarm.Init(panelWidth, panelHeight, p.Density, s.Clock().Now().UnixNano())

	// Advance particle positions.
	s.swarm.Advance(elapsed, p, panelWidth, panelHeight)

	// Render particles to image.
	var img *image.RGBA
	if isMono {
		img = s.swarm.RenderMono(panelWidth, panelHeight, p.Glow)
	} else {
		img = s.swarm.RenderColor(panelWidth, panelHeight)
	}

	// Compose into sprites via Compositor.
	compositor := widgets.NewCompositor(widgets.SuppressionContext{
		Slow:            false,
		AvailableWidth:  panelWidth,
		AvailableHeight: panelHeight,
	})
	compositor.Add(&staticSprite{sprite: &widgets.Sprite{
		Image:    img,
		Position: image.Point{},
		Label:    "particles-frame",
	}})

	// Construct bridge and StyleContext per architecture.
	ctx := style.NewStyleContext(hints).WithFrameTime(s.Clock().Now())

	bestStyleName := particlesRegistry.BestFitName(hints, "attract_particles")
	snap := source.Snapshot{Sprites: compositor.Sprites(), Policy: p, Slow: false}
	st := particlesRegistry.Lookup(bestStyleName)
	vd := st.Build(snap, p, ctx)

	vd.StyleReport = style.StyleReport{Name: bestStyleName, Reason: "fitness"}

	return vd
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
	if p.Drift > 0.2 {
		p.Drift = 0.2
	}
	if p.Glow > 0.35 {
		p.Glow = 0.35
	}
	if p.Speed > 0.85 {
		p.Speed = 0.85
	}
	return p
}

// RenderCacheKey returns a change-detection string for the particles mode.
func (s *State) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(fmt.Sprintf("attract_particles:%d|%s", s.Frames(), GetPolicy().Fingerprint()))
}

type staticSprite struct {
	sprite *widgets.Sprite
}

func (s *staticSprite) RenderFrame() *widgets.Sprite { return s.sprite }
