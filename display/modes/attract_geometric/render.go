package attract_geometric

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/styles"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView advances the simulation, renders the frame, and hands it to the
// resolved style to place. Slow-refresh panels get the settled frame; fast
// panels get the live animation.
func (s *State) BuildView() style.ViewData {
	hints, ok := modehints.Current()
	if !ok {
		return style.ViewData{Items: []string{"error"}}
	}

	panelWidth, panelHeight := panelSize(hints)
	policy := tunePolicyForUltraLowRes(GetPolicy(), panelWidth, panelHeight)

	fade := style.Capability(hints.Capability).FadeStyle()
	var img *image.RGBA
	if isFastPanel(hints) {
		img = s.liveFrame(panelWidth, panelHeight, policy, fade)
	} else {
		img = s.slowImage(panelWidth, panelHeight, policy, fade)
	}

	name := styles.ResolveBestStyleName(hints)
	ctx := style.NewStyleContext(hints).WithFrameTime(s.Clock().Now())
	vd := styles.Registry().Lookup(name).Build(source.GeometricFrame{Policy: policy, Image: img}, policy, ctx)
	vd.StyleReport = style.StyleReport{Name: name, Reason: "fitness"}
	return vd
}

// liveFrame advances the animation by one frame and renders it.
func (s *State) liveFrame(panelWidth, panelHeight int, policy source.Policy, fade texteffect.FadeStyle) *image.RGBA {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Initialize on first call or if panel dimensions changed.
	if !s.initialized || s.panelW != panelWidth || s.panelH != panelHeight {
		s.initAnimState(panelWidth, panelHeight)
	}
	s.tickFrame()

	return source.RenderFrame(s.clusters, s.fragmentState.ActiveFragments, s.time, panelWidth, panelHeight, policy.GlowIntensity, fade)
}

// RenderCacheKey returns a change-detection key for the display runtime.
func (s *State) RenderCacheKey() uint32 {
	hints, ok := modehints.Current()
	if ok && !isFastPanel(hints) {
		return SlowRenderCacheKey()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return region.CalcRegionCacheKey(s.Frames(), GetPolicy().Fingerprint())
}

// isFastPanel reports whether the panel refreshes fast enough to animate.
// Slow (e-paper) panels get the settled frame only.
func isFastPanel(hints textlayout.TextHints) bool {
	return style.Capability(hints.Capability).Fast()
}

// panelSize returns the panel's pixel size, degrading to 240x240 when the
// hints are not yet set.
func panelSize(hints textlayout.TextHints) (width, height int) {
	if hints.PixelWidth == 0 || hints.PixelHeight == 0 {
		return 240, 240
	}
	return hints.PixelWidth, hints.PixelHeight
}
