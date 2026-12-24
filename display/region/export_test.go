package region

import (
	"errors"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
)

// NewRegionManager creates a RegionManager with no screens, for tests.
// Production code builds the manager with NewRegionManagerWithScreens.
func NewRegionManager(vd *VirtualDisplay) *RegionManager {
	rm, err := NewRegionManagerWithScreens(vd, nil)
	if err != nil {
		panic(err) // unreachable: there are no screens to reject
	}
	return rm
}

// IsSwitchError reports whether err is a *modeapi.SwitchError of kind k.
func IsSwitchError(err error, k modeapi.SwitchErrKind) bool {
	var se *modeapi.SwitchError
	return errors.As(err, &se) && se.Kind == k
}

// WithTickInterval sets the global frame tick interval to d.
func WithTickInterval(d time.Duration) RenderLoopOption {
	return func(rl *RenderLoop) {
		rl.tick = d
	}
}

// SetModeForTesting switches r to mode at once, without a RegionManager, for
// tests that drive a bare Region. Production code switches through
// RegionManager.
func SetModeForTesting(r *Region, mode string) error {
	return r.setMode(mode, nil)
}

// TestingLoopControl is a LoopControl for tests that render or dispatch to a
// bare Region: it applies every switch at once with SetModeForTesting, with
// no allowed-modes check.
type TestingLoopControl struct{}

func (TestingLoopControl) SwitchOnLoop(r *Region, mode modeapi.ModeID, _ modeapi.SwitchCause) error {
	return SetModeForTesting(r, string(mode))
}

func (TestingLoopControl) ForceOnLoop(r *Region, mode modeapi.ModeID, _ modeapi.SwitchCause) error {
	return SetModeForTesting(r, string(mode))
}

// StepOnLoop is not supported on a bare Region, which has no allowed-mode
// list to step through.
func (TestingLoopControl) StepOnLoop(*Region, int, modeapi.SwitchCause) error { return nil }

// TogglePause reports the pipeline as never paused: a bare Region has none.
func (TestingLoopControl) TogglePause() bool { return false }

// Resume does nothing on a bare Region.
func (TestingLoopControl) Resume() {}

// RegionNamed finds nothing: a bare Region belongs to no layout.
func (TestingLoopControl) RegionNamed(string) (*Region, bool) { return nil, false }

// TestPerRegionTicker exposes per-region ticker state for the external tests package.
type TestPerRegionTicker struct {
	Region   *Region
	Interval time.Duration
	LastFire time.Time
}

// TestValidateSpec exposes validateSpec to the external tests package.
func (rm *RegionManager) TestValidateSpec(spec RegionSpec) error {
	return rm.validateSpec(spec)
}

// TestValidateSpecCore exposes validateSpecCore to the external tests package.
func (rm *RegionManager) TestValidateSpecCore(spec RegionSpec) error {
	return rm.validateSpecCore(spec)
}

// TestAppendRegion appends a prebuilt region to the manager for external tests.
func (rm *RegionManager) TestAppendRegion(r *Region) {
	rm.regions = append(rm.regions, r)
	rm.byName[strings.ToLower(r.name)] = r
}

// TestSetMode assigns the region's current mode for external tests.
func (r *Region) TestSetMode(mode string) {
	r.storeMode(mode)
}

// TestSetInstance assigns the region's active instance for external tests.
func (r *Region) TestSetInstance(instance modeapi.ModeInstance) {
	r.instance = instance
}

// TestRenderFrame exposes renderFrame to the external tests package.
func (rl *RenderLoop) TestRenderFrame() {
	rl.renderFrame()
}

// TestRenderDueRegions exposes renderDueRegions to the external tests package.
func (rl *RenderLoop) TestRenderDueRegions(now time.Time) {
	rl.renderDueRegions(now)
}

// TestFlush exposes flush to the external tests package.
func (rl *RenderLoop) TestFlush() {
	rl.flush()
}

// TestInitRegionTickers exposes initRegionTickers to the external tests package.
func (rl *RenderLoop) TestInitRegionTickers() {
	rl.initRegionTickers()
}

// TestMinSleepDuration exposes minSleepDuration to the external tests package.
func (rl *RenderLoop) TestMinSleepDuration() time.Duration {
	return rl.minSleepDuration()
}

// TestHasTickRateResolver reports whether a per-region resolver is configured.
func (rl *RenderLoop) TestHasTickRateResolver() bool {
	return rl.tickRateResolver != nil
}

// TestSetRegionTickers installs a complete ticker set for external tests.
func (rl *RenderLoop) TestSetRegionTickers(tickers []TestPerRegionTicker) {
	if tickers == nil {
		rl.regionTickers = nil
		return
	}
	rl.regionTickers = make([]*PerRegionTicker, len(tickers))
	for i, ticker := range tickers {
		rl.regionTickers[i] = &PerRegionTicker{
			region:   ticker.Region,
			interval: ticker.Interval,
			lastFire: ticker.LastFire,
		}
	}
}

// TestSetRegionTicker updates one ticker slot for external tests.
func (rl *RenderLoop) TestSetRegionTicker(index int, interval time.Duration, lastFire time.Time) {
	rl.regionTickers[index].interval = interval
	rl.regionTickers[index].lastFire = lastFire
}

// TestRegionTickers snapshots ticker state for external tests.
func (rl *RenderLoop) TestRegionTickers() []TestPerRegionTicker {
	if rl.regionTickers == nil {
		return nil
	}
	tickers := make([]TestPerRegionTicker, len(rl.regionTickers))
	for i, ticker := range rl.regionTickers {
		tickers[i] = TestPerRegionTicker{
			Region:   ticker.region,
			Interval: ticker.interval,
			LastFire: ticker.lastFire,
		}
	}
	return tickers
}
