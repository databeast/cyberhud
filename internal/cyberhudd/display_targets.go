package cyberhudd

import (
	"fmt"
	"image"
	"io"
	"log"
	"sort"
	"strings"

	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"
)

// isI2COnly reports whether a driver definition supports only I2C (no SPI factory).
func isI2COnly(drv driver.Definition) bool {
	return drv.NewI2C != nil && drv.NewSPI == nil
}

// indexedTarget pairs a screen's index and controller with its draw target.
type indexedTarget struct {
	index      int
	controller string
	target     driver.DrawTarget
}

// screenController is a screen's controller, lowercased, or the default
// controller when it names none.
func screenController(s panels.Screen) string {
	c := string(s.Controller.Normal())
	if c == "" {
		c = driver.DefaultController
	}
	return c
}

// initDisplayTargets opens every screen of the panel. It is the one place a
// panels.Screen (its wiring and driver configuration) is read; what the rest
// of the runtime knows of a screen is its panels.Geometry.
func initDisplayTargets(profile panels.Definition, spiDevice string) ([]region.ScreenPosition, func(), string, error) {
	primary := profile.Primary()

	// Determine communication mode for logging.
	commMode := "SPI"
	if !profile.Multi() && primary.Wiring.I2C != "" {
		commMode = "I2C"
	}
	log.Printf("display: init panel=%q controller=%s mode=%s", profile.Name, controllerForLog(profile), commMode)

	// Log available buses before any open attempt.
	i2cBuses := i2creg.All()
	spiBuses := spireg.All()
	i2cNames := make([]string, len(i2cBuses))
	for i, ref := range i2cBuses {
		i2cNames[i] = ref.Name
	}
	spiNames := make([]string, len(spiBuses))
	for i, ref := range spiBuses {
		spiNames[i] = ref.Name
	}
	log.Printf("display: available buses i2c=[%s] spi=[%s]", strings.Join(i2cNames, " "), strings.Join(spiNames, " "))

	// Log output pin assignment.
	pinOrUnassigned := func(name panels.Pin) string {
		if name == "" {
			return "unassigned"
		}
		return string(name)
	}
	var w panels.Wiring
	if !profile.Multi() {
		w = primary.Wiring
	}
	log.Printf("display: pin assignment DC=%s RST=%s BL=%s BUSY=%s",
		pinOrUnassigned(w.DC), pinOrUnassigned(w.RST), pinOrUnassigned(w.BL), pinOrUnassigned(w.Busy))

	if len(profile.Screens) == 0 {
		return nil, func() {}, "", fmt.Errorf("display: panel %q has no screens", profile.Name)
	}

	// targets collects (index, DrawTarget) pairs in insertion order;
	// we sort by index later to produce left-to-right positioning.
	targets := make([]indexedTarget, 0, 4)

	closers := make([]io.Closer, 0, 4)
	cleanup := func() {
		for i := len(closers) - 1; i >= 0; i-- {
			_ = closers[i].Close()
		}
	}

	if !profile.Multi() {
		controller := screenController(primary)
		drv, ok := driver.Get(controller)
		if !ok {
			log.Printf("display: unrecognized controller %q; registered drivers: %v", primary.Controller, driver.Names())
			return nil, func() {}, "", fmt.Errorf("unsupported display controller %q", primary.Controller)
		}

		var target driver.DrawTarget
		switch {
		case drv.NewHost != nil:
			// Host path: the driver opens its own output (a compositor on a DRM
			// display), so there is no bus to open and no panel GPIO to resolve.
			t, err := drv.NewHost(primary.Driver)
			if err != nil {
				return nil, func() {}, "", fmt.Errorf("display: %s output: %w", controller, err)
			}
			if c, ok := t.(io.Closer); ok {
				closers = append(closers, c)
			}
			target = t
			b := t.Bounds()
			log.Printf("display: %s ready (%dx%d %s host output)", profile.Name, b.Dx(), b.Dy(), strings.ToUpper(controller))
		case isI2COnly(drv) || primary.Wiring.I2C != "":
			// I2C path: skip GPIO pin resolution entirely.
			log.Printf("display: i2c bus=%q addr=0x%02X", primary.Wiring.I2C, primary.Driver.I2CAddr)
			t, bus, ctrl, err := initI2CDisplayTarget(primary.Wiring.I2C, string(primary.Controller), primary.Driver)
			if err != nil {
				return nil, func() {}, "", err
			}
			closers = append(closers, bus)
			target, controller = t, ctrl
			b := t.Bounds()
			log.Printf("display: %s ready (%dx%d %s)", profile.Name, b.Dx(), b.Dy(), strings.ToUpper(controller))
		default:
			// SPI path: resolve GPIO pins and open the SPI port. The -spi flag
			// overrides the panel's device; neither leaves the platform
			// default.
			spiName := strings.TrimSpace(spiDevice)
			if spiName == "" && !primary.Wiring.SPI.IsZero() {
				spiName = primary.Wiring.SPI.String()
			}
			t, port, ctrl, err := initDisplayTarget(spiName, primary)
			if err != nil {
				return nil, func() {}, "", err
			}
			closers = append(closers, port)
			target, controller = t, ctrl
			b := t.Bounds()
			log.Printf("display: %s ready (%dx%d %s)", profile.Name, b.Dx(), b.Dy(), strings.ToUpper(controller))
		}
		// A single-screen panel's position carries no controller, as before.
		targets = append(targets, indexedTarget{index: 0, target: target})
		positions, err := buildPositions(targets, profile.Geometries(), false)
		if err != nil {
			cleanup()
			return nil, func() {}, "", err
		}
		return positions, cleanup, controller, nil
	}

	// Pre-flight: verify all required SPI buses can be opened before touching any GPIO pins.
	// This prevents driving DC/RST/BL pins for partially-initialized screens when a bus is missing.
	requiredSPI := map[string]bool{}
	for _, s := range profile.Screens {
		// I2C screens need no SPI bus, and host screens open their own output
		// (rejected below on a multi-screen panel).
		if drv, ok := driver.Get(screenController(s)); ok && (isI2COnly(drv) || drv.NewHost != nil) {
			continue
		}
		requiredSPI[s.Wiring.SPI.String()] = true
	}
	var missingSPI []string
	for name := range requiredSPI {
		port, err := spireg.Open(name)
		if err != nil {
			missingSPI = append(missingSPI, name)
		} else {
			_ = port.Close()
		}
	}
	if len(missingSPI) > 0 {
		sort.Strings(missingSPI)
		log.Printf("display: panel %q requires SPI bus(es) %v but they could not be opened", profile.Name, missingSPI)
		return nil, func() {}, "", fmt.Errorf("display: panel %q requires SPI bus(es) %v but they could not be opened; check dtoverlay settings and reboot", profile.Name, missingSPI)
	}

	primaryController := ""
	for i, s := range profile.Screens {
		controller := screenController(s)
		drv, ok := driver.Get(controller)
		if !ok {
			log.Printf("display: unrecognized controller %q; registered drivers: %v", s.Controller, driver.Names())
			cleanup()
			return nil, func() {}, "", fmt.Errorf("unsupported display controller %q", s.Controller)
		}
		if drv.NewHost != nil {
			cleanup()
			return nil, func() {}, "", fmt.Errorf("display: controller %q opens its own output and cannot be one screen of a multi-screen panel", s.Controller)
		}

		var target driver.DrawTarget
		var via string
		if isI2COnly(drv) {
			t, bus, ctrl, err := initI2CDisplayTarget(s.Wiring.I2C, string(s.Controller), s.Driver)
			if err != nil {
				cleanup()
				return nil, func() {}, "", err
			}
			closers = append(closers, bus)
			target, controller, via = t, ctrl, s.Wiring.I2C
		} else {
			spiName := s.Wiring.SPI.String()
			if i == 0 && strings.TrimSpace(spiDevice) != "" {
				spiName = strings.TrimSpace(spiDevice)
			}
			t, port, ctrl, err := initDisplayTarget(spiName, s)
			if err != nil {
				cleanup()
				return nil, func() {}, "", err
			}
			closers = append(closers, port)
			target, controller, via = t, ctrl, spiName
		}
		targets = append(targets, indexedTarget{index: i, controller: controller, target: target})
		b := target.Bounds()
		log.Printf("display[%d] %s ready (%dx%d %s via %s)", i, s.Name, b.Dx(), b.Dy(), strings.ToUpper(controller), via)
		if i == 0 {
			primaryController = controller
		}
	}

	positions, err := buildPositions(targets, profile.Geometries(), true)
	if err != nil {
		cleanup()
		return nil, func() {}, "", err
	}
	return positions, cleanup, primaryController, nil
}

// controllerForLog is the controller the init log names: a single screen's,
// "virtual" for several.
func controllerForLog(profile panels.Definition) string {
	if profile.Multi() {
		return "virtual"
	}
	return screenController(profile.Primary())
}

// initDisplayTarget initialises one SPI-connected screen on the SPI device
// spiName ("" for the platform default).
func initDisplayTarget(spiName string, screen panels.Screen) (driver.DrawTarget, spi.PortCloser, string, error) {
	spiPort, err := spireg.Open(spiName)
	if err != nil {
		log.Printf("display: spi device=%q open=error err=%q", spiName, err.Error())
		return nil, nil, "", err
	}
	log.Printf("display: spi device=%q open=ok", spiName)

	w := screen.Wiring
	dc := pinOut(string(w.DC))
	log.Printf("display: pin DC=%q type=DC found=%t", w.DC, dc != nil)

	rst := pinOut(string(w.RST))
	log.Printf("display: pin RST=%q type=RST found=%t", w.RST, rst != nil)

	bl := pinOut(string(w.BL))
	if w.BL == "" {
		log.Printf("display: pin BL=%q type=BL found=false (unassigned)", w.BL)
	} else {
		log.Printf("display: pin BL=%q type=BL found=%t", w.BL, bl != nil)
	}

	busy := pinIn(string(w.Busy))
	if w.Busy == "" {
		log.Printf("display: pin BUSY=%q type=BUSY found=false (unassigned)", w.Busy)
	} else {
		log.Printf("display: pin BUSY=%q type=BUSY found=%t", w.Busy, busy != nil)
	}

	if dc == nil {
		log.Printf("display: required pin missing name=%q type=DC", w.DC)
		_ = spiPort.Close()
		return nil, nil, "", errGPIO(string(w.DC) + " (DC) not found")
	}
	if rst == nil {
		log.Printf("display: required pin missing name=%q type=RST", w.RST)
		_ = spiPort.Close()
		return nil, nil, "", errGPIO(string(w.RST) + " (RST) not found")
	}

	controller := screenController(screen)
	drv, ok := driver.Get(controller)
	if !ok {
		_ = spiPort.Close()
		return nil, nil, "", fmt.Errorf("unsupported display controller %q", screen.Controller)
	}

	cfg := screen.Driver
	log.Printf("display: driver factory id=%s type=SPI config=%dx%d madctl=0x%02X", controller, cfg.Width, cfg.Height, cfg.MADCTL)
	dev, err := drv.NewSPI(spiPort, dc, rst, bl, busy, cfg)
	if err != nil {
		log.Printf("display: driver factory error id=%s type=SPI err=%q", controller, err.Error())
		_ = spiPort.Close()
		return nil, nil, "", err
	}
	return dev, spiPort, controller, nil
}

// buildPositions converts the opened targets into []region.ScreenPosition from
// the screens' geometries. Screens are placed left to right by index unless
// they declare positions. A screen with no name is "main" on a single-screen
// panel and "screen<N>" otherwise. multi marks a multi-screen panel, whose
// positions carry their screens' controllers and capabilities.
//
// Returns an error if no screen has positive-dimension bounds.
func buildPositions(targets []indexedTarget, geoms []panels.Geometry, multi bool) ([]region.ScreenPosition, error) {
	if len(targets) == 0 {
		return nil, fmt.Errorf("display: no screens available for position layout")
	}

	// Sort targets by ascending index for deterministic ordering.
	sort.Slice(targets, func(i, j int) bool {
		return targets[i].index < targets[j].index
	})

	explicit := false
	for _, g := range geoms {
		if g.Position != nil {
			explicit = true
		}
	}

	positions := make([]region.ScreenPosition, 0, len(targets))
	hasPositiveBounds := false

	// Track cumulative X offset for auto-positioning (when no explicit positions).
	xOffset := 0
	for _, it := range targets {
		var g panels.Geometry
		if it.index < len(geoms) {
			g = geoms[it.index]
		}
		b := it.target.Bounds()
		w, h := b.Dx(), b.Dy()

		// When the screen is rotated 90° or 270°, the logical (VD) dimensions
		// are the transpose of the hardware dimensions.
		logW, logH := w, h
		if g.Rotation.Quarter() {
			logW, logH = h, w
		}

		// Compute the screen's position within the virtual display coordinate space.
		var bounds image.Rectangle
		if explicit && g.Position != nil {
			bounds = image.Rect(g.Position.X, g.Position.Y, g.Position.X+logW, g.Position.Y+logH)
		} else {
			bounds = image.Rect(xOffset, 0, xOffset+logW, logH)
			xOffset += logW
		}

		if logW > 0 && logH > 0 {
			hasPositiveBounds = true
		}

		// A single-screen panel's screen is "main", the same name per-screen
		// orientation uses for it, so its sliced regions are main.0, main.1...
		name := g.Name
		if name == "" {
			if len(targets) == 1 {
				name = "main"
			} else {
				name = fmt.Sprintf("screen%d", it.index)
			}
		}

		sp := region.ScreenPosition{
			Index:       it.index,
			Name:        name,
			Bounds:      bounds,
			Target:      it.target,
			Rotation:    int(g.Rotation),
			Orientation: g.Orientation,
			MirrorX:     g.MirrorX,
			PPI:         g.PPI,
			// The driver's declared capability, on every screen: a region
			// takes it over whatever the driver's TextHints report.
			Capability: g.Capability,
		}
		if multi {
			sp.Controller = it.controller
		}
		if hp, ok := it.target.(textlayout.TextHintProvider); ok {
			sp.HintProvider = hp.TextHints
		}
		positions = append(positions, sp)
	}

	if !hasPositiveBounds {
		return nil, fmt.Errorf("display: no screen has positive-dimension bounds")
	}

	return positions, nil
}

// clearScreensOnExit blanks all non-e-paper screens to prevent burn-in when
// the daemon exits. E-paper displays are skipped because they retain their
// image without power and a refresh cycle would be unnecessary.
func clearScreensOnExit(screens []region.ScreenPosition, profile panels.Definition) {
	controllerByIndex := make(map[int]string, len(screens))
	for i, s := range profile.Screens {
		controllerByIndex[i] = screenController(s)
	}
	if !profile.Multi() {
		// Single-screen panel: every region screen is the one controller's.
		for _, s := range screens {
			controllerByIndex[s.Index] = screenController(profile.Primary())
		}
	}

	for _, s := range screens {
		ctrl := controllerByIndex[s.Index]
		if isEPaperController(ctrl) {
			log.Printf("display: skipping clear for e-paper screen %q (index %d, controller %s)", s.Name, s.Index, ctrl)
			continue
		}
		b := s.Target.Bounds()
		black := image.NewRGBA(b)
		// image.NewRGBA zero-initializes all pixels to transparent black (0,0,0,0).
		// For display purposes this renders as black on all supported controllers.
		if err := s.Target.DrawImage(black); err != nil {
			log.Printf("display: failed to clear screen %q on exit: %v", s.Name, err)
		} else {
			log.Printf("display: cleared screen %q (index %d) on exit", s.Name, s.Index)
		}
	}
}
