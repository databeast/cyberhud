package attract_starfield

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_starfield/source"
	"github.com/databeast/cyberhud/display/modes/attract_starfield/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
)

// maxTickElapsed caps the per-frame advancement to prevent visual jumps.
const maxTickElapsed = 80 * time.Millisecond

// State is one starfield effect's per-instance state: its frame clock and
// count, and its stars. Each mode instance owns one, so regions running the
// mode animate independently. The zero value is ready to use.
type State struct {
	displaymodes.Animation
	field source.Field
}

// BuildView produces a complete starfield frame as style.ViewData.
func (s *State) BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	panelWidth := hints.PixelWidth
	panelHeight := hints.PixelHeight

	// Graceful fallback if no dimensions available.
	if panelWidth == 0 || panelHeight == 0 {
		panelWidth = 128
		panelHeight = 128
	}
	p = tunePolicyForUltraLowRes(p, panelWidth, panelHeight)

	// The travel speed policy drives the region clock, so the step below is
	// already at the configured speed.
	s.ApplySpeed(frameclock.Speed(p.Speed))

	// Slow path: produce static starfield scatter.
	if starfieldRegistry.BestFitIsSlow(hints, "attract_starfield") {
		st, reason := style.ResolveStyle(starfieldRegistry, hints, "attract_starfield", "")
		vd := styles.BuildStillView(panelWidth, panelHeight, p)
		if st != nil {
			vd.StyleReport = style.StyleReport{Name: st.Name(), Reason: reason}
		}
		return vd
	}

	// Initialize star population if needed.
	if !s.field.Inited() {
		s.field.Init(panelWidth, panelHeight, p, s.Clock().Now().UnixNano())
	}

	elapsed := s.Step(maxTickElapsed)

	// Advance stars outward from center.
	s.field.Advance(elapsed, p, panelWidth, panelHeight)

	// Render stars to sprite.
	sprite := s.field.Render(panelWidth, panelHeight, p)

	// Build compositor.
	compositor := widgets.NewCompositor(widgets.SuppressionContext{
		Slow:            false,
		AvailableWidth:  panelWidth,
		AvailableHeight: panelHeight,
	})
	compositor.Add(source.NewStaticSprite(sprite))

	ctx := style.NewStyleContext(hints).WithFrameTime(s.Clock().Now())
	st, reason := style.ResolveStyle(starfieldRegistry, hints, "attract_starfield", "")
	snap := source.Snapshot{Policy: p, Slow: false}
	vd := st.Build(snap, p, ctx)

	vd.Sprites = compositor.Sprites()
	vd.StyleReport = style.StyleReport{Name: st.Name(), Reason: reason}

	return vd
}

// RenderCacheKey returns a change-detection key incorporating the frame count
// and policy fingerprint.
func (s *State) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(fmt.Sprintf("attract_starfield:%d|%s", s.Frames(), GetPolicy().Fingerprint()))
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
	if p.Layers > 2 {
		p.Layers = 2
	}
	if p.Speed > 0.9 {
		p.Speed = 0.9
	}
	return p
}
