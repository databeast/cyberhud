package testsnapshot

import (
	"fmt"
	"image"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	stemmapkg "github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panels/pngpanel"
	"github.com/databeast/cyberhud/runtime/action"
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

	runPipeline(t, cfg, nil, func(panel *pngpanel.PNGPanel, fb *image.RGBA) {
		if err := panel.DrawImage(fb); err != nil {
			t.Fatalf("snapshottest: panel.DrawImage failed: %v", err)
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

	// 1. Create PNGPanel with configured dimensions and color mode.
	panel := createPanel(t, cfg)

	// 2. Create Surface matching panel dimensions.
	bounds := image.Rect(0, 0, cfg.width, cfg.height)
	surf := surface.New(bounds)

	// 3. Create Region with PNGPanel's TextHints via ScreenPosition.
	screenPos := region.ScreenPosition{
		Bounds:       bounds,
		HintProvider: hintProviderFor(cfg, panel),
	}
	reg := region.NewRegionWithScreens("test", bounds, surf, []region.ScreenPosition{screenPos}, "", 0, 0)
	runRegion(t, cfg, reg, panel, onPass, onFinal)
}

// hintProviderFor is the panel's text hints, adjusted to the configured
// display category so a mono or slow style is resolved and drawn the way it
// is on that kind of panel.
func hintProviderFor(cfg *snapshotConfig, panel *pngpanel.PNGPanel) func() textlayout.TextHints {
	hintProvider := panel.TextHints
	if cfg.displayCategory != nil && *cfg.displayCategory == CategoryMono {
		hintProvider = func() textlayout.TextHints {
			hints := panel.TextHints()
			hints.Capability = textlayout.CapMonoFast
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
				hints.Capability = textlayout.CapColorSlow
			} else {
				hints.Capability = textlayout.CapGrayscaleSlow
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
func runRegion(t *testing.T, cfg *snapshotConfig, reg *region.Region, panel *pngpanel.PNGPanel,
	onPass func(panel *pngpanel.PNGPanel, fb *image.RGBA),
	onFinal func(panel *pngpanel.PNGPanel, fb *image.RGBA),
) {
	t.Helper()

	// The region's clock is manual, starting at a fixed instant and stepped
	// once per pass below. It is installed before SetMode, so a mode that
	// records a baseline at activation takes it from this clock. The clock
	// belongs to this region alone, so concurrent snapshots cannot disturb
	// each other's timing.
	regionClock := frameclock.NewManual(FrameClockStart)
	reg.SetClock(regionClock)

	// 4. Wire ModeFactory so SetMode can resolve mode IDs to instances.
	// Hints are propagated to mode packages via modehints before construction.
	reg.SetModeFactory(func(id string, hints textlayout.TextHints) (region.ModeInstance, bool) {
		modehints.PropagateHints(hints)
		inst, ok := displaymodes.GetInstance(id)
		if !ok {
			return nil, false
		}
		return inst, true
	})

	// 5. Run Reset callback (clears global state before setup).
	if cfg.reset != nil {
		cfg.reset()
	}

	if cfg.scanner != nil {
		restoreScanner := stemmapkg.SetScannerForTest(cfg.scanner)
		defer restoreScanner()
	}

	// 6. Set the active mode on the region.
	_ = reg.SetMode(cfg.modeID)

	// Set mode-specific globals if configured.
	if cfg.warnings != nil {
		displaymodes.Warnings = cfg.warnings
	}

	// 8. Run PreRender callback (mode-specific state setup).
	if cfg.preRender != nil {
		cfg.preRender()
	}

	// 9. Build RegionRenderer (modes self-source their dependencies via
	// package singletons — no injected scanner/gpiomgr/modeState needed).
	renderer := ui.NewRegionRenderer(cfg.monochrome, nil, nil)

	// 10. Render frames, stepping the clock before each pass so time-gated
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
		if err := renderer.Render(reg); err != nil {
			t.Fatalf("snapshottest: RegionRenderer.Render failed on frame %d: %v", n, err)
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
				t.Fatalf("snapshottest: mode %q at %dx%d never became ready after %d render passes "+
					"(frame interval %v, elapsed %v)",
					cfg.modeID, cfg.width, cfg.height, passes,
					cfg.frameInterval, time.Duration(passes)*cfg.frameInterval)
			}
			passes++
			renderPass(passes)
		}
	}

	// 13. Hand the final framebuffer to the caller.
	if onFinal != nil {
		onFinal(panel, reg.Surface().FrameBuffer())
	}

	// 14. Deactivate the mode to stop any background goroutines (e.g., thermal
	// sampling loop) that were started by Activate() during SetMode.
	if inst := reg.Instance(); inst != nil {
		inst.Deactivate()
	}
}

// pressActions hands each action to the region's mode as the input
// dispatcher does (runtime/ui.RegionInputDispatcher): the instance owns its
// cursor, so it gets no cursor or item count. Navigation is not followed.
func pressActions(reg *region.Region, acts []action.Action) {
	inst := reg.Instance()
	if inst == nil {
		return
	}
	h := inst.ActionHandler()
	if h == nil {
		return
	}
	for _, a := range acts {
		_ = h.HandleAction(a, 0, 0)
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
		t.Fatalf("snapshottest: pngpanel.New failed: %v", err)
	}
	return panel
}

// outputPath computes the path to the rendered PNG file.
// The framework calls DrawImage exactly once on a fresh PNGPanel, so the
// panel's internal counter will always be 1. The filename is always _0001.png.
func outputPath(cfg *snapshotConfig) string {
	return filepath.Join(cfg.outputDir, fmt.Sprintf("%s_%04d.png", cfg.basename, 1))
}
