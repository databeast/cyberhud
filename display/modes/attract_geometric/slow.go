package attract_geometric

import (
	"image"
	"math"
	"sync"

	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// slowFrameCache caches one instance's static frame for slow-refresh panels.
type slowFrameCache struct {
	sync.Mutex
	img         *image.RGBA
	fingerprint string
	panelW      int
	panelH      int
	fade        texteffect.FadeStyle
}

// slowImage produces the static frozen frame for slow-refresh panels.
// It renders one frame at time=0 with all clusters at fadeInFactor=1.0,
// omits all pseudocode text fragments, and returns that single frame.
// The cached frame is only re-rendered when the policy fingerprint or
// panel dimensions change.
func (s *State) slowImage(panelWidth, panelHeight int, policy source.Policy, fade texteffect.FadeStyle) *image.RGBA {
	cache := &s.slow
	fp := policy.Fingerprint()

	cache.Lock()
	defer cache.Unlock()

	// Return cached frame if policy and panel dimensions haven't changed.
	if cache.img != nil &&
		cache.fingerprint == fp &&
		cache.panelW == panelWidth &&
		cache.panelH == panelHeight &&
		cache.fade == fade {
		return cache.img
	}

	// Generate clusters deterministically for the static frame.
	rng := s.newRNG()
	baseCount := int(math.Round(float64(10) * policy.Density))
	clusters := source.InitializeClusters(panelWidth, panelHeight, baseCount, rng)

	// Force all clusters to fadeInFactor=1.0 at time=0 by setting SpawnTime
	// to negative FadeInDuration. This ensures:
	//   elapsed = 0 - (-FadeInDuration) = FadeInDuration
	//   fadeInFactor = FadeInDuration / FadeInDuration = 1.0
	for i := range clusters {
		clusters[i].SpawnTime = -clusters[i].FadeInDuration
	}

	// Render at time=0 with no fragments (nil).
	img := source.RenderFrame(clusters, nil, 0, panelWidth, panelHeight, policy.GlowIntensity, fade)

	cache.img = img
	cache.fade = fade
	cache.fingerprint = fp
	cache.panelW = panelWidth
	cache.panelH = panelHeight
	return img
}

// SlowRenderCacheKey returns a cache key that only changes on policy fingerprint change.
func SlowRenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(0, GetPolicy().Fingerprint())
}
