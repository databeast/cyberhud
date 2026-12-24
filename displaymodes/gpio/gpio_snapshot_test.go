package gpio

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/adafruit_15x7_charlieplex"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_1_3hat"
	"github.com/databeast/cyberhud/internal/snapshot"

	"github.com/databeast/cyberhud/displaymodes/gpio/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// fakeGPIOManager is a deterministic, hardware-free GPIO source for snapshots.
//
// The real *gpiomgr.Manager sources pin state from the periph gpioreg registry,
// which is empty on a dev/CI host with no Pi hardware: every pin comes back
// ModeUnknown/Low, so BuildView takes its "GPIO unavailable"/"GPIO idle" path
// and every snapshot renders the same empty message instead of a real layout.
// This fake returns a fixed, representative roster so each style renders actual
// content and the snapshot corpus is stable across runs and machines.
type fakeGPIOManager struct{ pins []gpiomgr.PinState }

func (f fakeGPIOManager) Snapshot() []gpiomgr.PinState { return f.pins }

func (f fakeGPIOManager) PanelSnapshot() []gpiomgr.PinState { return fixturePanelStates }

// fixturePanelPinsOf is the panel whose own pins the panel view shows: the
// Waveshare 1.3" LCD HAT, which has plenty (its SPI0 bus, DC, RST and BL,
// and eight buttons), where the roster's CharliePlex has only its shared
// I2C1. The panel view shows nothing else, so the two never meet in one
// frame.
const fixturePanelPinsOf = "waveshare-1.3hat"

// fixturePanelPins is that panel's pin assignments, as the daemon passes
// them to the mode.
var fixturePanelPins = func() []source.PanelPin {
	def, err := panels.Get(fixturePanelPinsOf)
	if err != nil {
		panic(err)
	}
	var out []source.PanelPin
	for _, a := range def.PinAssignments() {
		n, err := strconv.Atoi(strings.TrimPrefix(a.GPIO, "GPIO"))
		if err != nil {
			panic(err)
		}
		out = append(out, source.PanelPin{Label: a.Label, GPIO: n, Shared: a.Bus != ""})
	}
	return out
}()

// fixturePanelStates is what that panel's pins are doing: SPI0 up, DC
// switching faster than the sampler can count (the panel is being drawn),
// reset released and the backlight on, every button idle (pulled HIGH) but
// KEY1, which is held.
var fixturePanelStates = []gpiomgr.PinState{
	{Number: 5, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 6, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 8, Mode: gpiomgr.ModeAlt, Func: "SPI0_CE0"},
	{Number: 10, Mode: gpiomgr.ModeAlt, Func: "SPI0_MOSI"},
	{Number: 11, Mode: gpiomgr.ModeAlt, Func: "SPI0_SCLK"},
	{Number: 13, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 16, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 19, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 20, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 21, Mode: gpiomgr.ModeInput, Func: "In", Level: false},
	{Number: 24, Mode: gpiomgr.ModeOutput, Func: "Out", Level: true},
	{Number: 25, Mode: gpiomgr.ModeOutput, Func: "Out", Activity: gpiomgr.Cycling, Rate: 25},
	{Number: 26, Mode: gpiomgr.ModeInput, Func: "In", Level: true},
	{Number: 27, Mode: gpiomgr.ModeOutput, Func: "Out", Level: true},
}

// fixturePanel is the panel the snapshot roster is wired for: the Adafruit
// 15x7 CharliePlex FeatherWing. It sits on I2C1 and has no inputs, so it
// takes no header pin for itself: it shares I2C1 (GPIO 2 and 3), and the
// roster is all 26 header GPIOs, the way a cyberdeck with a small I2C display
// and many peripherals looks.
const fixturePanel = "adafruit-15x7-charlieplex"

// fixtureFuncs is what each header pin is doing in the snapshot roster. A busy
// deployment: 23 of the 26 pins are in use (only 16, 20 and 21 are idle), as
// five buses (I2C1, shared with the display; SPI0 with all five pins; UART0;
// and PWM0 and PWM1 on two pins each), seven standalone outputs (one of them,
// GPIO17, a heartbeat LED cycling at 1 Hz) and three inputs. Each bus pin has
// the share of samples it spent HIGH: the idle-HIGH lines (chip selects, I2C,
// UART) show how busy they are, the PWM outputs their duty. Pin numbers and
// functions follow the real BCM pinmux.
var fixtureFuncs = map[int]gpiomgr.PinState{
	2:  {Mode: gpiomgr.ModeAlt, Func: "I2C1_SDA", HighShare: 0.97},
	3:  {Mode: gpiomgr.ModeAlt, Func: "I2C1_SCL", HighShare: 0.96},
	7:  {Mode: gpiomgr.ModeAlt, Func: "SPI0_CE1", HighShare: 1},
	8:  {Mode: gpiomgr.ModeAlt, Func: "SPI0_CE0", HighShare: 0.88},
	9:  {Mode: gpiomgr.ModeAlt, Func: "SPI0_MISO", HighShare: 0.5},
	10: {Mode: gpiomgr.ModeAlt, Func: "SPI0_MOSI", HighShare: 0.5},
	11: {Mode: gpiomgr.ModeAlt, Func: "SPI0_SCLK", HighShare: 0.06},
	12: {Mode: gpiomgr.ModeAlt, Func: "PWM0_OUT", HighShare: 0.37},
	13: {Mode: gpiomgr.ModeAlt, Func: "PWM1_OUT", HighShare: 0.75},
	14: {Mode: gpiomgr.ModeAlt, Func: "UART0_TX", HighShare: 0.96},
	15: {Mode: gpiomgr.ModeAlt, Func: "UART0_RX", HighShare: 1},
	18: {Mode: gpiomgr.ModeAlt, Func: "PWM0_OUT", HighShare: 0.37},
	19: {Mode: gpiomgr.ModeAlt, Func: "PWM1_OUT", HighShare: 0.75},
	4:  {Mode: gpiomgr.ModeOutput, Level: true, Func: "Out"},
	5:  {Mode: gpiomgr.ModeOutput, Level: false, Func: "Out"},
	6:  {Mode: gpiomgr.ModeOutput, Level: true, Func: "Out"},
	17: {Mode: gpiomgr.ModeOutput, Level: true, Func: "Out", Activity: gpiomgr.Cycling, Rate: 1},
	22: {Mode: gpiomgr.ModeOutput, Level: false, Func: "Out"},
	24: {Mode: gpiomgr.ModeOutput, Level: true, Func: "Out"},
	25: {Mode: gpiomgr.ModeOutput, Level: false, Func: "Out"},
	23: {Mode: gpiomgr.ModeInput, Level: true, Func: "In"},
	26: {Mode: gpiomgr.ModeInput, Level: false, Func: "In"},
	27: {Mode: gpiomgr.ModeInput, Level: true, Func: "In"},
}

// snapshotPins is the deterministic pin roster used across all GPIO snapshots:
// the pins a manager built for fixturePanel tracks, each configured as
// fixtureFuncs says. It is taken from a real manager, so a pin the panel
// claims is absent from it exactly as it is on the daemon.
var snapshotPins = func() []gpiomgr.PinState {
	def, err := panels.Get(fixturePanel)
	if err != nil {
		panic(err)
	}
	m := gpiomgr.New(def.ClaimedPins()...)
	m.MarkShared(def.SharedPins()...)
	pins := m.Snapshot()
	for i := range pins {
		if f, ok := fixtureFuncs[pins[i].Number]; ok {
			pins[i].Mode, pins[i].Level, pins[i].Func = f.Mode, f.Level, f.Func
			pins[i].Activity, pins[i].Rate, pins[i].HighShare = f.Activity, f.Rate, f.HighShare
		}
	}
	return pins
}()

// fixtureHostBuses is what the kernel says about the fixture's buses: an
// spidev user program on SPI0 chip select 0, a kernel device with no driver
// on chip select 1, and an RTC bound to its driver on I2C1, which runs at
// 100 kHz.
func fixtureHostBuses([]int) source.HostBuses {
	return source.HostBuses{
		SPI:      []host.SPIDevice{{Bus: 0, ChipSelect: 0, Driver: "spidev"}, {Bus: 0, ChipSelect: 1}},
		I2C:      []host.I2CDevice{{Bus: 1, Addr: 0x68, Name: "ds3231", Driver: "rtc-ds1307"}},
		I2CClock: map[int]host.Frequency{1: 100000},
	}
}

// fixtureScanned is the STEMMA scanner's devices on I2C1: the display
// itself, an environment sensor, and a humidity sensor whose cable is out.
func fixtureScanned() []source.ScannedDevice {
	return []source.ScannedDevice{
		{Bus: "/dev/i2c-1", Addr: 0x44, Name: "SHT30/SHT31 humidity sensor", Present: false},
		{Bus: "/dev/i2c-1", Addr: 0x74, Name: "IS31FL3731 display", Present: true},
		{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280/BMP280 env sensor", Present: true},
	}
}

// useFixtureHost installs the fixture's kernel and scanner facts and the
// panel view's panel pins.
func useFixtureHost() {
	source.HostBusesOf = fixtureHostBuses
	source.ScannedDevices = fixtureScanned
	SetPanelPins(fixturePanelPins)
}

// testGpioPolicy returns the deterministic policy used across all GPIO
// snapshot tests: the default, in cyan, drawing the given sub-style.
func testGpioPolicy(substyle string) Policy {
	p := DefaultPolicy()
	p.Color = true
	p.FGColor = "cyan"
	p.Substyle = substyle
	return p
}

func categoryString(category snapshot.DisplayCategory) string {
	switch category {
	case snapshot.CategoryMono:
		return "mono"
	case snapshot.CategoryMonoSlow:
		return "mono-slow"
	case snapshot.CategoryGrayscale:
		return "grayscale"
	case snapshot.CategoryGrayscaleSlow:
		return "grayscale-slow"
	case snapshot.CategoryColorSlow:
		return "color-slow"
	default:
		return "color"
	}
}

// TestGpioStylePins guards the snapshot tests: each style must be the one
// selected on its own panel, so its snapshot shows it.
func TestGpioStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "gpio", gpioRegistry)
}

// framesPerReading paces the story GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is gpio's snapshots: every style over the fixed roster, named
// {width}x{height}_{style}_{category}_0001.png, and the story as a GIF on the
// square median panel and on a 128x32 strip, one scripted reading every
// framesPerReading frames. On both the list is longer than the panel, so the
// GIFs show it paging.
//
// The deterministic fake manager is registered in Reset, BEFORE the instance
// is constructed: the gpio instance captures source.GPIOManager() at
// construction, so a fake set in the pre-render step would be too late.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "gpio",
		Styles: snapshot.FromRegistry(Registry()),
		Basename: func(s snapshot.StyleInfo) string {
			return formatBasename(s.Width, s.Height, s.Name, categoryString(s.Category()))
		},
		Reset: func() {
			useFixtureHost()
			SetGPIOManager(fakeGPIOManager{pins: snapshotPins})
		},
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() { SetPolicy(testGpioPolicy(s.Substyle)) }
		},
		GIFs: []snapshot.GIFSpec{
			storyGIF("color-fast-240x240", ""),
			storyGIF("mono-fast-128x32", ""),
			storyGIF("color-fast-240x240-buses", "buses"),
		},
	}
}

// storyGIF records the story on the named style, of the given sub-style.
func storyGIF(name, substyle string) snapshot.GIFSpec {
	mgr := &storyGPIOManager{}
	story := testGpioPolicy(substyle)
	story.FGColor = DefaultPolicy().FGColor
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerReading * storyReadings),
		snapshot.WithReset(func() {
			mgr.reading = 0
			useFixtureHost()
			SetGPIOManager(mgr)
		}),
		snapshot.WithPreRender(func() { SetPolicy(story) }),
		snapshot.WithBeforeFrame(func(frame int) {
			mgr.reading = min(frame/framesPerReading, storyReadings-1)
		}),
	}}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// storyGPIOManager plays a scripted pin roster, one reading at a time.
type storyGPIOManager struct{ reading int }

func (m *storyGPIOManager) Snapshot() []gpiomgr.PinState { return storyPins(m.reading) }

func (m *storyGPIOManager) PanelSnapshot() []gpiomgr.PinState { return fixturePanelStates }

// storyReadings is the length of the GPIO story, in readings: 10 seconds.
const storyReadings = 20

// storyPins is reading i of the story, over the snapshot roster. The
// heartbeat LED on GPIO17 blinks throughout, which does not hold the list on
// its page: for the first three seconds the pages turn every dwell. Then the
// button on GPIO23 is pressed (the input pulled LOW), which brings its page up
// at once wherever the list is; the relay on GPIO22 latches on in response a
// reading later, which brings its page up in turn; the button is released;
// and the heartbeat stops, holding LOW, which is a change worth its page.
func storyPins(i int) []gpiomgr.PinState {
	pins := append([]gpiomgr.PinState(nil), snapshotPins...)
	for k := range pins {
		switch pins[k].Number {
		case 23:
			pins[k].Level = i < 6 || i > 9
		case 22:
			pins[k].Level = i >= 7
		case 17:
			pins[k].Level = i%2 == 0 && i < 14
			if i >= 14 {
				pins[k].Activity, pins[k].Rate = gpiomgr.Steady, 0
			}
		case 8:
			// SPI0's chip select 0 gets busy while the relay is on: its
			// device is being written to.
			if i >= 7 {
				pins[k].HighShare = 0.4
			}
		case 14:
			// The UART goes quiet once the button is released.
			if i > 9 {
				pins[k].HighShare = 1
			}
		}
	}
	return pins
}

// formatBasename produces the output filename prefix:
//
//	{width}x{height}_{style}_{category}
func formatBasename(width, height int, styleName, category string) string {
	return fmt.Sprintf("%dx%d_%s_%s", width, height, styleName, category)
}
