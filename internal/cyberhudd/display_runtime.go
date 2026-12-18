package cyberhudd

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"

	"github.com/databeast/cyberhud/display/catalog"
	systemdsource "github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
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

func resolveInputConfig(pins panels.InputPins) (input.Config, int) {
	cfg := input.Config{}
	detected := 0
	if pin := pinIn(pins.Key1); pin != nil {
		cfg.Key1 = pin
		detected++
	}
	if pin := pinIn(pins.Key2); pin != nil {
		cfg.Key2 = pin
		detected++
	}
	if pin := pinIn(pins.Key3); pin != nil {
		cfg.Key3 = pin
		detected++
	}
	if pin := pinIn(pins.JoyUp); pin != nil {
		cfg.JoyUp = pin
		detected++
	}
	if pin := pinIn(pins.JoyDown); pin != nil {
		cfg.JoyDown = pin
		detected++
	}
	if pin := pinIn(pins.JoyLeft); pin != nil {
		cfg.JoyLeft = pin
		detected++
	}
	if pin := pinIn(pins.JoyRight); pin != nil {
		cfg.JoyRight = pin
		detected++
	}
	if pin := pinIn(pins.JoyPressed); pin != nil {
		cfg.JoyPressed = pin
		detected++
	}

	// Log each declared input pin and whether it was resolved.
	type namedPin struct {
		name  string
		value string
		found bool
	}
	declared := []namedPin{
		{"Key1", pins.Key1, cfg.Key1 != nil},
		{"Key2", pins.Key2, cfg.Key2 != nil},
		{"Key3", pins.Key3, cfg.Key3 != nil},
		{"JoyUp", pins.JoyUp, cfg.JoyUp != nil},
		{"JoyDown", pins.JoyDown, cfg.JoyDown != nil},
		{"JoyLeft", pins.JoyLeft, cfg.JoyLeft != nil},
		{"JoyRight", pins.JoyRight, cfg.JoyRight != nil},
		{"JoyPressed", pins.JoyPressed, cfg.JoyPressed != nil},
	}
	var parts []string
	for _, d := range declared {
		if d.value != "" {
			parts = append(parts, fmt.Sprintf("%s=%s resolved=%t", d.name, d.value, d.found))
		}
	}
	if len(parts) > 0 {
		log.Printf("display: input pins %s", strings.Join(parts, " "))
	}

	return cfg, detected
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
// with ui.NewDisplay, wires the InputDispatcher and TickRateResolver,
// hands the bound RegionManager and FlushPath to bound, and blocks on the
// RenderLoop until stopCh is closed. An error means initialisation failed and
// bound was not called. restore applies a mode's saved policy; it runs before
// every activation.
func runDisplayWithRegions(
	stopCh <-chan struct{},
	profile panels.Definition,
	enableInput bool,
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
	var events <-chan input.Event
	inputEnabled := false
	if enableInput && profile.Inputs.Any() {
		cfg, detected := resolveInputConfig(profile.Inputs)
		if detected == 0 {
			log.Printf("input: no input pins detected for panel %q; switching to passive mode", profile.Name)
		} else {
			inputHandler, err := input.New(cfg, 20*time.Millisecond)
			if err != nil {
				return err
			}
			inputHandler.Start()
			defer inputHandler.Stop()
			events = inputHandler.Events()
			inputEnabled = true
			log.Printf("input: %d pin(s) initialized (KEY1, KEY2, KEY3, joystick)", detected)
		}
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
		ModeValidator: displaymodes.IsKnown,
		Events:        events,
		PanelProduct:  strings.TrimSpace(profile.Name),
		PanelPPI:      profile.PPI,
		ConfigPPI:     configPPI,
	}
	// The plan uses the -noinput flag, not detected pins, as before: a panel
	// whose pins are missing still prefers the menu when input was asked for.
	activationModes(PlanRegions(profile, enableInput, catalog.SystemdBootPolicy{}), &config)

	// ── Activate panel: regions, mode factory and renderer ───────────────
	// Each region constructs its modes with its own hints and clock (Req 8.1),
	// and every instance gets the panel's pin notices. The snapshot harness
	// builds its display through the same ui.NewDisplay.
	var warnings []string
	if notices := panels.PinNotices(profile); len(notices) > 0 {
		for _, n := range notices {
			log.Printf("pin info: %s", n)
		}
		warnings = notices
	}
	inputMapper := ui.BuildInputMapper(inputSet(profile.Inputs))
	activation, err := ui.NewDisplay(config, displaymodes.FactoryWithWarnings(warnings), inputMapper,
		ui.WithShutdownTakeover(hostLifecycle{}, displaymodes.Systemd))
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
	dispatcher := ui.NewRegionInputDispatcher(inputMapper)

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
