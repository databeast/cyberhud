// Package cyberhudd implements the background daemon that drives SPI and I2C displays
// attached to a Raspberry Pi (any model with a 40-pin GPIO header).
//
// A built-in display panel must be selected at startup.
//
// A Unix domain socket at /run/cyberhudd/console.sock provides programmatic
// access using a simple line-oriented protocol (see internal/runtime/console).
//
// Usage:
//
//	cyberhudd [flags]
//
// Flags:
//
//	-socket   path to the Unix domain socket  (default /run/cyberhudd/console.sock)
//	-i2c      comma-separated I2C bus paths   (default /dev/i2c-1)
//	-scan     I2C re-scan interval            (default 2s)
//	-nodisplay        skip display/input init             (useful for headless testing)
//	-noinput          disable GPIO buttons/joystick       (useful for display-only panels)
//	-panel            select a built-in display panel
//	-list-panels      print built-in panel names and exit
//	-pprof            serve Go runtime profiles on an address (off by default)
package cyberhudd

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	cyclemode "github.com/databeast/cyberhud/display/modes/cycle"
	gpiomode "github.com/databeast/cyberhud/display/modes/gpio"
	gpioControlSource "github.com/databeast/cyberhud/display/modes/gpio_control/source"
	stemmapkg "github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/region"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
	"github.com/databeast/cyberhud/runtime/console"
	"periph.io/x/host/v3"
)

// Main runs the cyberhudd daemon.
func Main() {
	socketPath := flag.String("socket", "/run/cyberhudd/console.sock",
		"path to the Unix domain socket")
	i2cBuses := flag.String("i2c", "/dev/i2c-1",
		"comma-separated I2C bus paths to scan for STEMMA QT / QWIIC devices")
	scanInterval := flag.Duration("scan", 2*time.Second,
		"interval between STEMMA QT / QWIIC I2C bus re-scans")
	noDisplay := flag.Bool("nodisplay", false,
		"disable display and input (headless / testing mode)")
	configPath := flag.String("config", "",
		"optional path to JSON configuration file (CLI flags take precedence)")
	noInput := flag.Bool("noinput", false,
		"disable GPIO input even when the selected panel provides buttons")
	displayProfileName := flag.String("panel", "",
		"built-in display panel (or set display.panel in the config); without one the daemon runs with no display: "+panels.Supported())
	spiDevice := flag.String("spi", "", "optional SPI device name for display (e.g. SPI0.0)")
	displayWidth := flag.Int("display-width", -1,
		"override display width in pixels for the selected panel")
	displayHeight := flag.Int("display-height", -1,
		"override display height in pixels for the selected panel")
	displayMADCTL := flag.String("display-madctl", "",
		"override MADCTL byte (decimal or hex, e.g. 0x20)")
	displayRotate := flag.String("display-rotate", "",
		"rotate display 180 degrees (true/false, overrides panel default)")
	displayXOffset := flag.Int("display-x-offset", -1,
		"override X offset for panels that require a shifted framebuffer")
	displayYOffset := flag.Int("display-y-offset", -1,
		"override Y offset for panels that require a shifted framebuffer")
	displayDC := flag.String("display-dc", "",
		"override the display data/command GPIO pin name")
	displayRST := flag.String("display-rst", "",
		"override the display reset GPIO pin name")
	displayBL := flag.String("display-bl", "",
		"override the display backlight GPIO pin name (use 'none' to disable backlight control)")
	displayBusy := flag.String("display-busy", "",
		"override the e-ink display busy GPIO pin name")
	displayPPI := flag.Float64("display-ppi", 0,
		"Override PPI for the display panel (0 = use panel/config default)")
	inputKey1 := flag.String("input-key1", "", "override GPIO pin name for KEY1")
	inputKey2 := flag.String("input-key2", "", "override GPIO pin name for KEY2")
	inputKey3 := flag.String("input-key3", "", "override GPIO pin name for KEY3")
	inputUp := flag.String("input-up", "", "override GPIO pin name for D-pad up")
	inputDown := flag.String("input-down", "", "override GPIO pin name for D-pad down")
	inputLeft := flag.String("input-left", "", "override GPIO pin name for D-pad left")
	inputRight := flag.String("input-right", "", "override GPIO pin name for D-pad right")
	inputPress := flag.String("input-press", "", "override GPIO pin name for D-pad press")
	listPanels := flag.Bool("list-panels", false,
		"print the built-in panel names, one per line, and exit")
	bootConfigPanel := flag.String("boot-config", "",
		"print the Raspberry Pi config.txt lines the named panel still needs, one per line, and exit")
	bootConfigApply := flag.Bool("boot-config-apply", false,
		"with -boot-config: add the missing lines to config.txt and report the change")
	bootConfigFile := flag.String("boot-config-file", "",
		"with -boot-config: the config.txt to use instead of finding it")
	pprofAddr := flag.String("pprof", "",
		"serve Go runtime profiles on this address (e.g. 127.0.0.1:6060); empty disables")
	flag.Parse()
	if *listPanels {
		for _, name := range panels.Names() {
			fmt.Println(name)
		}
		return
	}
	if *bootConfigPanel != "" {
		def, err := panels.Get(*bootConfigPanel)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cyberhud: %v\n", err)
			os.Exit(2)
		}
		if err := runBootConfig(os.Stdout, def.Name, def.BootConfig, *bootConfigFile, *bootConfigApply); err != nil {
			fmt.Fprintf(os.Stderr, "cyberhud: %v\n", err)
			os.Exit(1)
		}
		return
	}
	file, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	rc, err := resolveConfig(daemonFlags{
		socket: socketPath, i2c: i2cBuses, scan: scanInterval,
		noDisplay: noDisplay, noInput: noInput, panel: displayProfileName,
		width: displayWidth, height: displayHeight, xOffset: displayXOffset, yOffset: displayYOffset,
		madctl: displayMADCTL, rotate: displayRotate, ppi: displayPPI,
		dc: displayDC, rst: displayRST, bl: displayBL, busy: displayBusy,
		key1: inputKey1, key2: inputKey2, key3: inputKey3,
		up: inputUp, down: inputDown, left: inputLeft, right: inputRight, press: inputPress,
	}, seenFlags(), file)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Without a panel, or with -nodisplay, the daemon runs headless: the
	// console starts with no display and display verbs say so (Req 32.3).
	havePanel := rc.Display.Panel != ""
	headless := rc.Display.Disabled || !havePanel
	var profile panels.Definition
	if havePanel {
		profile, err = panels.Resolve(rc.Display.Panel, rc.PanelOverrides())
		if err != nil {
			log.Fatalf("panel: %v", err)
		}
	}

	log.SetFlags(log.Ldate | log.Ltime | log.Lmsgprefix)
	log.SetPrefix("[cyberhudd] ")

	// Log startup configuration for diagnostics
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	log.Printf("CYBERHUD DAEMON STARTING")
	log.Printf("  Panel:       %s (%s, %dx%d)", profile.Name, profile.ControllerName(), profile.Primary().Driver.Width, profile.Primary().Driver.Height)
	if !rc.Display.NoInput && profile.Inputs.Any() {
		log.Printf("  Input:       enabled")
	} else if !rc.Display.NoInput {
		log.Printf("  Input:       no pins configured (using passive mode)")
	} else {
		log.Printf("  Input:       disabled (-noinput flag)")
	}
	if rc.Display.Disabled {
		log.Printf("  Display:     disabled (-nodisplay flag)")
	} else if !havePanel {
		log.Printf("  Display:     none (no -panel or display.panel configured)")
	}
	if *configPath != "" {
		log.Printf("  Config file: %s", *configPath)
	}
	log.Printf("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	startPprof(*pprofAddr)

	// ── periph host initialisation ────────────────────────────────────────
	if _, err := host.Init(); err != nil {
		log.Fatalf("periph host init: %v", err)
	}

	// ── STEMMA QT / QWIIC scanner configuration ──────────────────────────
	// Provide I2C bus names and scan interval to the stemma package so that
	// Activate() can create the scanner when the stemma mode becomes active.
	buses := strings.Split(rc.I2C, ",")
	stemmapkg.SetScannerConfig(buses, rc.Scan)
	log.Printf("STEMMA QT / QWIIC scanner configured (buses: %s, interval: %s)",
		rc.I2C, rc.Scan)

	// ── GPIO manager ──────────────────────────────────────────────────────
	gpioManager := gpiomgr.New()
	gpiomode.SetGPIOManager(gpioManager)
	gpioControlSource.SetGPIOControlManager(gpioManager)
	log.Printf("GPIO manager started")

	// ── Console socket ────────────────────────────────────────────────────
	if err := os.MkdirAll(filepath.Dir(rc.Socket), 0o755); err != nil {
		log.Fatalf("create socket directory: %v", err)
	}

	// ── PolicyStore (mode policy persistence) ─────────────────────────────
	policyStore := NewPolicyStore()
	if len(rc.Policies) > 0 {
		policyStore.Load(rc.Policies)
		for modeID := range rc.Policies {
			if !displaymodes.IsKnownInstance(modeID) {
				log.Printf("WARNING: config policies: unrecognized mode %q (ignored)", modeID)
			}
		}
		log.Printf("loaded %d mode policies from config", len(rc.Policies))
	}

	// Register the PolicyStore as the centralized policy change listener.
	// Whenever any mode's CmdHandler applies key=value changes, the updated
	// policy snapshot is automatically captured in the PolicyStore.
	catalog.OnPolicyChange = policyStore.Set

	// Signals are caught from here on, so one arriving during display
	// initialisation still shuts down in order.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	// ── Display + input (skipped when headless) ───────────────────────────
	// The display goroutine reports the bound display on boundCh, or its
	// initialisation error on errCh, and closes done once it has stopped and
	// cleaned up (Req 31.1, 32.1).
	stopUI := make(chan struct{})
	done := make(chan struct{})
	var (
		display console.Display
		orient  console.Orienter
	)
	if headless {
		close(done)
	} else {
		type boundDisplay struct {
			rm *region.RegionManager
			fp *region.FlushPath
		}
		boundCh := make(chan boundDisplay, 1)
		errCh := make(chan error, 1)
		go func() {
			defer close(done)
			errCh <- runDisplayWithRegions(stopUI, profile, !rc.Display.NoInput, *spiDevice, rc.Display.PPI, rc.Display.Layout, policyStore.RestoreInto,
				func(rm *region.RegionManager, fp *region.FlushPath) { boundCh <- boundDisplay{rm, fp} })
		}()
		select {
		case b := <-boundCh:
			display, orient = b.rm, b.fp
			cyclemode.WireControl(modeControl{b.rm})
		case err := <-errCh:
			if err == nil {
				err = errors.New("the display stopped before it started")
			}
			log.Printf("display: initialisation failed: %v", err)
			os.Exit(1)
		case sig := <-sigCh:
			log.Printf("received signal %s during display initialisation – shutting down", sig)
			close(stopUI)
			waitDisplay(done)
			return
		}
	}

	// ── Console socket (only once the display is bound; D15) ──────────────
	consoleServer := console.New(rc.Socket, stemmaReader{}, gpioManager, func() string {
		if !havePanel {
			return ""
		}
		return panels.BuildPinReport(profile)
	}, display, orient, rc.Dump, policyStore, console.NewConfigFile(*configPath))
	if err := consoleServer.Start(); err != nil {
		log.Printf("console server: %v", err)
		close(stopUI)
		waitDisplay(done)
		os.Exit(1)
	}
	log.Printf("console socket: %s", consoleServer.SocketPath())

	// ── Signal handling ───────────────────────────────────────────────────
	sig := <-sigCh
	log.Printf("received signal %s – shutting down", sig)

	// The console goes first, so no command waits on a stopping render loop.
	consoleServer.Stop()
	close(stopUI)
	waitDisplay(done)
	log.Printf("shutdown complete")
}

// displayStopTimeout caps how long shutdown waits for the display goroutine to
// stop and release its hardware.
const displayStopTimeout = 10 * time.Second

// waitDisplay waits for the display goroutine to finish, at most
// displayStopTimeout.
func waitDisplay(done <-chan struct{}) {
	select {
	case <-done:
	case <-time.After(displayStopTimeout):
		log.Printf("display: did not stop within %s; exiting anyway", displayStopTimeout)
	}
}
