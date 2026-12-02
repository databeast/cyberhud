package attract_shapes

import (
	"fmt"
	"time"

	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/attract_shapes/source"
	"github.com/databeast/cyberhud/display/modes/frameclock"
	"github.com/databeast/cyberhud/display/modes/attract_shapes/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// maxTickElapsed caps the per-frame advancement to prevent visual jumps when
// frames are occasionally delayed (e.g., GC pause or I/O stall).
const maxTickElapsed = 80 * time.Millisecond

// State is one shapes effect's per-instance state: its frame clock and count,
// and its scene. Each mode instance owns one, so regions running the mode
// animate independently. The zero value is ready to use.
type State struct {
	displaymodes.Animation
	scene source.Scene
}

// BuildView produces a complete shapes frame as style.ViewData.
// It is called by the display runtime each render cycle with the panel's text hints.
func (s *State) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}

	// Read current policy snapshot.
	p := GetPolicy()

	// Panel dimensions from hints.
	panelWidth := hints.PixelWidth
	panelHeight := hints.PixelHeight
	p = tunePolicyForUltraLowRes(p, panelWidth, panelHeight)

	// The rotation speed policy drives the region clock, so the step below is
	// already at the configured speed.
	s.ApplySpeed(frameclock.Speed(p.Speed))

	// Determine if this is an e-ink panel via best-fit style.
	isEink := resolveIsEink(hints)

	// E-ink path: produce a static frozen frame with no animation.
	if isEink {
		sprites := styles.BuildEinkSprites(p, panelWidth, panelHeight)
		return style.ViewData{
			
			Sprites: sprites,
		}
	}

	// Animated path: advance animation phase.
	elapsedSec := s.Step(maxTickElapsed).Seconds()

	// Ensure shapes are initialized for current dimensions and count.
	s.scene.Init(p, panelWidth, panelHeight, s.Clock().Now().UnixNano())

	// Advance rotation and scale oscillation for each shape.
	s.scene.Advance(elapsedSec, p)

	// Build sprites for the current frame.
	sprites := s.scene.BuildSprites(p, panelWidth, panelHeight, false)

	// Construct bridge and StyleContext per architecture.
	ctx := style.NewStyleContext(hints).WithFrameTime(s.Clock().Now())

	bestStyleName := resolveBestStyleName(hints)
	snap := source.Snapshot{Sprites: sprites, Policy: p, IsEink: false}
	st := shapesRegistry.Lookup(bestStyleName)
	vd := st.Build(snap, p, ctx)

	vd.StyleReport = style.StyleReport{Name: bestStyleName, Reason: "fitness"}

	return vd
}

// RenderCacheKey returns a change-detection string incorporating the monotonically
// increasing frame counter and the current policy fingerprint.
func (s *State) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(fmt.Sprintf("attract_shapes:%d|%s", s.Frames(), GetPolicy().Fingerprint()))
}

// resolveIsEink determines if the current panel is a slow-refresh (e-ink) panel
// based on the best-fit style from the registry.
func resolveIsEink(hints textlayout.TextHints) bool {
	s, _ := style.ResolveStyle(shapesRegistry, hints, "attract_shapes", "")
	reqs := s.Requirements()
	return reqs.Capability == style.MonoSlow ||
		reqs.Capability == style.GrayscaleSlow ||
		reqs.Capability == style.ColorSlow
}

// resolveBestStyleName returns the Name() of the best-fit style for the given hints.
func resolveBestStyleName(hints textlayout.TextHints) string {
	s, _ := style.ResolveStyle(shapesRegistry, hints, "attract_shapes", "")
	return s.Name()
}

func tunePolicyForUltraLowRes(p source.Policy, panelWidth, panelHeight int) source.Policy {
	longEdge, shortEdge := panelWidth, panelHeight
	if panelHeight > panelWidth {
		longEdge, shortEdge = panelHeight, panelWidth
	}
	if longEdge > 16 || shortEdge > 8 {
		return p
	}
	if p.ShapeCount > 2 {
		p.ShapeCount = 2
	}
	if p.Complexity > 4 {
		p.Complexity = 4
	}
	if p.PulseRate > 0.8 {
		p.PulseRate = 0.8
	}
	if p.Speed > 0.85 {
		p.Speed = 0.85
	}
	return p
}
