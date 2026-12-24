package snapshot

import (
	"fmt"
	"image"
	"path/filepath"
	"slices"
	"testing"
	"time"

	displaymodes "github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/hardware/panels/pngpanel"
	"github.com/databeast/cyberhud/runtime/ui"
)

// RenderSnapshot renders a single frame of the specified display mode through
// the full production pipeline and writes it to a PNG file.
// Returns the absolute path to the output PNG or calls t.Fatal on error.
func RenderSnapshot(t *testing.T, opts ...SnapshotOption) string {
	t.Helper()
	cfg := applyDefaults(opts)
	cfg.t = t
	validate(t, cfg, MaxFrameCount)
	skipUnderRace(t)

	runPipeline(t, cfg, nil, func(panel *pngpanel.PNGPanel, fb *image.RGBA) {
		if err := panel.DrawImage(fb); err != nil {
			t.Fatalf("snapshot: panel.DrawImage failed: %v", err)
		}
	})

	return outputPath(cfg)
}

// runPipeline wires the production render pipeline (PNGPanel, Region,
// ModeInstance, RegionRenderer) and drives it for the configured frames.
//
// onPass, when non-nil, runs after every render pass with the surface's frame
// buffer. The buffer is reused between passes, so an observer that keeps a
// frame must copy it. onFinal runs once after the last pass, before the mode
// is deactivated.
//
// RenderSnapshot and RenderAnimation share this so both observe exactly the
// same pipeline; they differ only in what they do with the frames.
func runPipeline(t *testing.T, cfg *snapshotConfig,
	onPass func(panel *pngpanel.PNGPanel, fb *image.RGBA),
	onFinal func(panel *pngpanel.PNGPanel, fb *image.RGBA),
) {
	t.Helper()

	// Create the PNGPanel with the configured dimensions and color mode.
	panel := createPanel(t, cfg)

	// Build the one-region display on the panel's screen, as the daemon
	// builds its own.
	d := newDisplay(t, cfg, panel)
	runRegion(t, cfg, d, panel, onPass, onFinal)
}

// newDisplay is the display a snapshot renders: one region on the PNG
// panel's screen, built by ui.NewDisplay as the daemon builds its own, with
// the registry's modes and the configured warnings.
func newDisplay(t *testing.T, cfg *snapshotConfig, panel *pngpanel.PNGPanel) *ui.Display {
	t.Helper()
	bounds := image.Rect(0, 0, cfg.width, cfg.height)
	d, err := ui.NewDisplay(region.PanelActivationConfig{
		Screens:     []region.ScreenPosition{screenFor(cfg, panel, bounds)},
		DefaultMode: cfg.modeID,
		AvailModes:  cfg.allowedModes(),
	}, displaymodes.FactoryWithWarnings(cfg.warnings), ui.WithLogf(t.Logf))
	if err != nil {
		t.Fatalf("snapshot: display construction failed: %v", err)
	}
	return d
}

// allowedModes is the snapshot region's allowed modes: the configured ones
// with the rendered mode among them, or the rendered mode alone.
func (cfg *snapshotConfig) allowedModes() []string {
	if len(cfg.availModes) == 0 {
		return []string{cfg.modeID}
	}
	modes := append([]string(nil), cfg.availModes...)
	for _, m := range modes {
		if m == cfg.modeID {
			return modes
		}
	}
	return append(modes, cfg.modeID)
}

// screenFor is the one screen a snapshot region sits on: the PNG panel, with
// the capability of the configured display category.
func screenFor(cfg *snapshotConfig, panel *pngpanel.PNGPanel, bounds image.Rectangle) region.ScreenPosition {
	hints := hintProviderFor(cfg, panel)
	return region.ScreenPosition{
		Bounds:       bounds,
		HintProvider: hints,
		Capability:   hints().Capability,
	}
}

// hintProviderFor is the panel's text hints, adjusted to the configured
// display category so a mono or slow style is resolved and drawn the way it
// is on that kind of panel.
func hintProviderFor(cfg *snapshotConfig, panel *pngpanel.PNGPanel) func() textlayout.TextHints {
	hintProvider := panel.TextHints
	if cfg.displayCategory != nil && *cfg.displayCategory == CategoryMono {
		hintProvider = func() textlayout.TextHints {
			hints := panel.TextHints()
			hints.Capability = panelcap.MonoFast
			hints.PreferEventRefresh = false
			hints.SupportsVerticalScroll = true
			hints.SupportsHorizontalScroll = true
			hints.SupportsAutoScroll = true
			hints.DefaultTickerDirection = textlayout.TickerDirectionVertical
			return hints
		}
	} else if cfg.displayCategory != nil && (*cfg.displayCategory == CategoryGrayscaleSlow || *cfg.displayCategory == CategoryColorSlow) {
		hintProvider = func() textlayout.TextHints {
			hints := panel.TextHints()
			if *cfg.displayCategory == CategoryColorSlow {
				hints.Capability = panelcap.ColorSlow
			} else {
				hints.Capability = panelcap.GrayscaleSlow
			}
			hints.PreferEventRefresh = true
			hints.SupportsVerticalScroll = false
			hints.SupportsHorizontalScroll = false
			hints.SupportsAutoScroll = false
			hints.DefaultTickerDirection = textlayout.TickerDirectionNone
			return hints
		}
	}
	return hintProvider
}

// runRegion runs the snapshot passes over a region built by runPipeline.
func runRegion(t *testing.T, cfg *snapshotConfig, d *ui.Display, panel *pngpanel.PNGPanel,
	onPass func(panel *pngpanel.PNGPanel, fb *image.RGBA),
	onFinal func(panel *pngpanel.PNGPanel, fb *image.RGBA),
) {
	t.Helper()
	reg, renderer := d.RegionManager.Regions()[0], d.Renderer

	// The region's clock is manual, starting at a fixed instant and stepped
	// once per pass below. It is installed before the switch, so a mode that
	// records a baseline at activation takes it from this clock. The clock
	// belongs to this region alone, so concurrent snapshots cannot disturb
	// each other's timing.
	regionClock := frameclock.NewManual(FrameClockStart)
	reg.SetClock(regionClock)

	// Run the Reset callback (clears global state before setup).
	if cfg.reset != nil {
		cfg.reset()
	}

	// Switch the region to the mode through the RegionManager, as the
	// daemon's startup does. No render loop runs, so the switch applies now.
	if _, err := d.RegionManager.Switch(reg.Name(), modeapi.ModeID(cfg.modeID), modeapi.CauseBootstrap); err != nil {
		t.Fatalf("snapshot: switching to mode %q failed: %v", cfg.modeID, err)
	}

	// Run the PreRender callback (mode-specific state setup).
	if cfg.preRender != nil {
		cfg.preRender()
	}

	// Render frames, stepping the clock before each pass so time-gated
	// animation advances through the production tick path.
	//
	// RegionRenderer.Render calls region.Instance().BuildView() directly.
	renderPass := func(n int) {
		regionClock.Advance(cfg.frameInterval)
		if cfg.beforeFrame != nil {
			cfg.beforeFrame(n)
		}
		if cfg.actions != nil {
			pressActions(reg, cfg.actions(n))
		}
		if err := renderer.Render(reg, nil); err != nil {
			t.Fatalf("snapshot: RegionRenderer.Render failed on frame %d: %v", n, err)
		}
		if onPass != nil {
			onPass(panel, reg.Surface().FrameBuffer())
		}
	}

	passes := 0
	for i := 0; i < cfg.frameCount; i++ {
		passes++
		renderPass(passes)
	}

	// When a readiness predicate is supplied the configured frame count is a
	// minimum: keep rendering until the mode reports it has something worth
	// capturing.
	if cfg.readyWhen != nil {
		for !cfg.readyWhen() {
			if passes >= MaxReadinessPasses {
				t.Fatalf("snapshot: mode %q at %dx%d never became ready after %d render passes "+
					"(frame interval %v, elapsed %v)",
					cfg.modeID, cfg.width, cfg.height, passes,
					cfg.frameInterval, time.Duration(passes)*cfg.frameInterval)
			}
			passes++
			renderPass(passes)
		}
	}

	// Hand the final framebuffer to the caller.
	if onFinal != nil {
		onFinal(panel, reg.Surface().FrameBuffer())
	}

	// Deactivate the mode to stop any background goroutines (e.g., thermal
	// sampling loop) that were started by the switch.
	if inst := reg.Instance(); inst != nil {
		inst.Deactivate()
	}
}

// pressActions invokes each action on the region's mode as the input
// dispatcher does (runtime/ui.RegionInputDispatcher): only an ID the mode
// advertises reaches it.
func pressActions(reg *region.Region, ids []action.ID) {
	inst := reg.Instance()
	if inst == nil {
		return
	}
	actor, ok := inst.(modeapi.Actor)
	if !ok {
		return
	}
	advertised := catalog.Actions(inst.ID())
	for _, id := range ids {
		if slices.ContainsFunc(advertised, func(d action.Def) bool { return d.ID == id }) {
			actor.Invoke(id)
		}
	}
}

// createPanel constructs a PNGPanel with the configured dimensions and color mode.
func createPanel(t *testing.T, cfg *snapshotConfig) *pngpanel.PNGPanel {
	t.Helper()

	panel, err := pngpanel.New(
		pngpanel.WithDimensions(cfg.width, cfg.height),
		pngpanel.WithColorMode(cfg.colorMode),
		pngpanel.WithOutputDir(cfg.outputDir),
		pngpanel.WithBasename(cfg.basename),
	)
	if err != nil {
		t.Fatalf("snapshot: pngpanel.New failed: %v", err)
	}
	return panel
}

// outputPath computes the path to the rendered PNG file.
// The framework calls DrawImage exactly once on a fresh PNGPanel, so the
// panel's internal counter will always be 1. The filename is always _0001.png.
func outputPath(cfg *snapshotConfig) string {
	return filepath.Join(cfg.outputDir, fmt.Sprintf("%s_%04d.png", cfg.basename, 1))
}
