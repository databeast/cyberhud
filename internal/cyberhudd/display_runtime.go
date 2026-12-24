package cyberhudd

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/modeapi"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/region"
	systemdsource "github.com/databeast/cyberhud/displaymodes/systemd/source"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
	"github.com/databeast/cyberhud/runtime/inputbindings"
	"github.com/databeast/cyberhud/runtime/ui"
)

// pinOut looks up a GPIO pin by name and returns it as gpio.PinOut.
// Returns nil when the pin is not found on this host.
func pinOut(name string) gpio.PinOut {
	p := gpioreg.ByName(name)
	if p == nil {
		return nil
	}
	if po, ok := p.(gpio.PinOut); ok {
		return po
	}
	return nil
}

// pinIn looks up a GPIO pin by name and returns it as gpio.PinIn.
// Returns nil when the pin is not found on this host (silently skipped).
func pinIn(name string) gpio.PinIn {
	p := gpioreg.ByName(name)
	if p == nil {
		return nil
	}
	if pi, ok := p.(gpio.PinIn); ok {
		return pi
	}
	return nil
}

type gpioError string

func errGPIO(msg string) error {
	return gpioError(msg)
}

func (e gpioError) Error() string {
	return "gpio: " + string(e)
}

// initI2CDisplayTarget initialises a single I2C-connected display.
func initI2CDisplayTarget(i2cBus string, controller string, config driver.DriverConfig) (driver.DrawTarget, i2c.BusCloser, string, error) {
	bus, err := i2creg.Open(i2cBus)
	if err != nil {
		log.Printf("display: i2c bus=%q open=error err=%q", i2cBus, err.Error())
		return nil, nil, "", fmt.Errorf("i2c bus %q: %w", i2cBus, err)
	}
	log.Printf("display: i2c bus=%q addr=0x%02X open=ok", i2cBus, config.I2CAddr)

	ctrl := strings.ToLower(strings.TrimSpace(controller))
	drv, ok := driver.Get(ctrl)
	if !ok {
		_ = bus.Close()
		return nil, nil, "", fmt.Errorf("unsupported controller %q", ctrl)
	}

	log.Printf("display: driver factory id=%s type=I2C config=%dx%d", ctrl, config.Width, config.Height)
	dev, err := drv.NewI2C(bus, config)
	if err != nil {
		log.Printf("display: driver factory error id=%s type=I2C err=%q", ctrl, err.Error())
		_ = bus.Close()
		return nil, nil, "", fmt.Errorf("controller %q: %w", ctrl, err)
	}
	return dev, bus, ctrl, nil
}

// startInput starts reading the panel's inputs, and the keyboard's key edges
// when keyEdges is not nil, into recognizer, and returns its gestures and a
// stop function. It returns a nil channel when the panel has no input pin on
// this host and there is no keyboard.
func startInput(profile panels.Definition, keyEdges <-chan input.Edge, recognizer *input.Recognizer) (<-chan input.Gesture, func(), error) {
	poller, missing, err := input.NewPoller(profile.Inputs, input.HostPins{}, input.DefaultDebounce)
	if err != nil {
		return nil, nil, err
	}
	for _, in := range missing {
		log.Printf("input: %s (%s) pin %s not found on this host; ignored", in.ID, in.Label, in.Pin)
	}
	if poller.Len() == 0 && keyEdges == nil {
		log.Printf("input: no input pins found for panel %q; switching to passive mode", profile.Name)
		return nil, func() {}, nil
	}
	done := make(chan struct{})
	edges := keyEdges
	if poller.Len() > 0 {
		poller.Start()
		edges = poller.Edges()
		if keyEdges != nil {
			edges = input.Merge(done, poller.Edges(), keyEdges)
		}
	}
	recognizer.Start(edges)
	log.Printf("input: %d pin input(s) initialized, keyboard %t", poller.Len(), keyEdges != nil)
	return recognizer.Gestures(), func() {
		close(done)
		poller.Stop()
		recognizer.Stop()
	}, nil
}

// isEPaperController reports whether the named controller's panel keeps its
// image without power, so it must not be blanked on exit.
func isEPaperController(controller string) bool {
	drv, ok := driver.Get(controller)
	if !ok {
		return false
	}
	return drv.RetainsWithoutPower
}

// runDisplayWithRegions initialises the display using the region-based render
// system. It constructs PanelActivationConfig, builds the regions and renderer
// with ui.NewDisplay, feeds the panel's inputs through recognizer and
// dispatches its gestures by bindings (keyEdges, if not nil, are the
// keyboard's key edges), wires the TickRateResolver,
// hands the bound RegionManager and FlushPath to bound, and blocks on the
// RenderLoop until stopCh is closed. An error means initialisation failed and
// bound was not called. restore applies a mode's saved policy; it runs before
// every activation.
func runDisplayWithRegions(
	stopCh <-chan struct{},
	profile panels.Definition,
	enableInput bool,
	recognizer *input.Recognizer,
	keyEdges <-chan input.Edge,
	bindings *inputbindings.Store,
	spiDevice string,
	configPPI float64,
	layouts map[string][]region.SliceConfig,
	restore func(modeID string),
	bound func(*region.RegionManager, *region.FlushPath),
) error {
	// ── Initialise display targets ────────────────────────────────────────
	screens, cleanupDisplays, _, err := initDisplayTargets(profile, spiDevice)
	if err != nil {
		return err
	}
	defer cleanupDisplays()

	// ── Resolve input ─────────────────────────────────────────────────────
	var events <-chan input.Gesture
	inputEnabled := false
	if enableInput && (len(profile.Inputs) > 0 || keyEdges != nil) && recognizer != nil {
		gestures, stop, err := startInput(profile, keyEdges, recognizer)
		if err != nil {
			return err
		}
		defer stop()
		events = gestures
		inputEnabled = gestures != nil
	} else if enableInput {
		log.Printf("input: disabled (no pins configured for this panel)")
	} else {
		log.Printf("input: disabled by user flag (-noinput)")
	}

	// ── Construct PanelActivationConfig ───────────────────────────────────
	// Log config PPI override if active.
	if configPPI > 0 {
		log.Printf("display: config PPI override active: %.1f", configPPI)
	}

	config := region.PanelActivationConfig{
		Screens:       screens,
		Layout:        nil, // nil = use default generation (single region covering full bounds)
		InputEnabled:  inputEnabled,
		ModeValidator: display.IsKnownInstance,
		Events:        events,
		PanelProduct:  strings.TrimSpace(profile.Name),
		PanelPPI:      profile.PPI,
		ConfigPPI:     configPPI,
	}
	// The plan goes by whether input was asked for (the -noinput flag), not by
	// which pins were detected: a panel whose pins are missing still prefers
	// the menu when input was asked for.
	activationModes(PlanRegions(profile, enableInput, catalog.SystemdBootPolicy{}), &config)

	// ── Activate panel: regions, mode factory and renderer ───────────────
	// Each region constructs its modes with its own hints and clock,
	// and every instance gets the panel's pin notices. The snapshot harness
	// builds its display through the same ui.NewDisplay.
	var warnings []string
	if notices := panels.PinNotices(profile); len(notices) > 0 {
		for _, n := range notices {
			log.Printf("pin info: %s", n)
		}
		warnings = notices
	}
	activation, err := ui.NewDisplay(config, display.FactoryWithWarnings(warnings),
		ui.WithShutdownTakeover(hostLifecycle{}, display.Systemd))
	if err != nil {
		return fmt.Errorf("region activation: %w", err)
	}
	// Every switch, whatever its cause (bootstrap, layout, console, input),
	// restores the mode's saved policy before Activate.
	if restore != nil {
		activation.RegionManager.SetActivationHook(func(_ *region.Region, mode modeapi.ModeID, _ modeapi.SwitchCause) {
			restore(string(mode))
		})
	}

	// ── Apply the configured layout ──────────────────────────────────────
	// A screen with an invalid layout keeps its default region, so a bad
	// entry costs the slicing but not the display.
	if withPanel, err := panelLayouts(profile, layouts, activation.RegionManager.Screens()); err != nil {
		log.Printf("display: panel %q layout ignored: %v", profile.Name, err)
	} else {
		layouts = withPanel
	}
	if len(layouts) > 0 {
		for screen, err := range activation.RegionManager.ApplyLayouts(layouts) {
			log.Printf("display: config display.layout for screen %q ignored: %v", screen, err)
		}
	}

	// ── Log display readiness ─────────────────────────────────────────────
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("DISPLAY INITIALIZED (region system)")
	log.Printf("  Panel:       %s", profile.Name)
	log.Printf("  Controller:  %s (%dx%d)", profile.ControllerName(), profile.Primary().Driver.Width, profile.Primary().Driver.Height)
	log.Printf("  Screens:     %d", len(screens))
	if inputEnabled {
		log.Printf("  Input:       active (interactive mode)")
	} else {
		log.Printf("  Input:       disabled (passive mode)")
	}
	log.Printf("  Default mode: %s", config.DefaultMode)
	for _, r := range activation.RegionManager.Regions() {
		hints := r.TextHints()
		log.Printf("  Surface %q: PPI=%.1f (%dx%d)", r.Name(), hints.PPI, hints.PixelWidth, hints.PixelHeight)
	}
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// ── Create RegionInputDispatcher ──────────────────────────────────────
	var lookup ui.BindingLookup
	if bindings != nil {
		lookup = bindings
	}
	dispatcher := ui.NewRegionInputDispatcher(lookup)

	// ── Create TickRateResolver ───────────────────────────────────────────
	tickResolver := &region.DefaultTickRateResolver{}

	// ── Configure RenderLoop ──────────────────────────────────────────────
	activation.RenderLoop.Apply(
		region.WithInputDispatcher(dispatcher),
		region.WithTickRateResolver(tickResolver),
	)

	// ── Hand over the bound display (console, cycle mode) ─────────────────
	if bound != nil {
		bound(activation.RegionManager, activation.FlushPath)
	}

	// ── Run render loop (blocking until stop) ─────────────────────────────
	go func() {
		<-stopCh
		activation.RenderLoop.Stop()
	}()

	activation.RenderLoop.Run()

	// Modes release their hardware (serial ports, GPIO, scanners).
	activation.RegionManager.Shutdown()

	// ── Clear non-e-paper screens on exit (burn-in prevention) ────────────
	// Not when the host is going down: the panel keeps the shutdown message
	// until power drops, and clearing would wipe it.
	if kind := systemdsource.PendingShutdown(time.Time{}); kind != systemdsource.ShutdownNone {
		log.Printf("display: host is shutting down, leaving the shutdown message on screen")
	} else {
		clearScreensOnExit(screens, profile)
	}

	return nil
}
