package attract_geometric

import (
	"image"
	"strings"

	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets"
)

// BuildView produces a complete geometric frame as style.ViewData.
func (s *State) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}

	panelWidth := hints.PixelWidth
	panelHeight := hints.PixelHeight

	// Degrade gracefully if hints are not yet set.
	if panelWidth == 0 || panelHeight == 0 {
		panelWidth = 240
		panelHeight = 240
	}

	if strings.Contains(styles.ResolveBestStyleName(hints), "-slow-") {
		return s.BuildSlowView(hints)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	// Initialize on first call or if panel dimensions changed.
	if !s.initialized || s.panelW != panelWidth || s.panelH != panelHeight {
		s.initAnimState(panelWidth, panelHeight)
	}

	// Advance frame tick.
	s.tickFrame()

	// Get policy for glow intensity.
	policy := tunePolicyForUltraLowRes(GetPolicy(), panelWidth, panelHeight)

	// Render frame.
	img := source.RenderFrame(s.clusters, s.fragmentState.ActiveFragments, s.time, panelWidth, panelHeight, s.scaleFactor, policy.GlowIntensity)

	// Construct bridge and StyleContext per architecture.
	ctx := style.NewStyleContext(hints).WithFrameTime(s.Clock().Now())

	snap := source.GeometricFrame{Policy: policy}
	st := styles.Registry().Lookup(styles.ResolveBestStyleName(hints))
	vd := st.Build(snap, policy, ctx)

	vd.Sprites = []widgets.Sprite{
		{
			Image:    img,
			Position: image.Point{},
			Bounds:   image.Rect(0, 0, panelWidth, panelHeight),
			Label:    "geometric-clusters",
		},
	}
	vd.StyleReport = style.StyleReport{Name: styles.ResolveBestStyleName(hints), Reason: "fitness"}

	return vd
}

// RenderCacheKey returns a change-detection string for the display runtime.
func (s *State) RenderCacheKey() uint32 {
	hints, ok := modehints.Current()
	if ok && strings.Contains(styles.ResolveBestStyleName(hints), "-slow-") {
		return SlowRenderCacheKey()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return region.CalcRegionCacheKey(s.Frames(), GetPolicy().Fingerprint())
}
