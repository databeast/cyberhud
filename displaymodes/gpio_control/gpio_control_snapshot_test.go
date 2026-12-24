package gpio_control

import (
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/waveshare_1_3hat"
	"github.com/databeast/cyberhud/internal/snapshot"
	"periph.io/x/conn/v3/gpio"
)

// TestGpioControlSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestGpioControlSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "gpio-control", gpioControlRegistry)
}

// fixturePanel is the panel the snapshot roster is wired for: the Waveshare
// 1.3" LCD HAT, whose joystick and keys are what a control mode is driven by.
// It takes 14 header pins for itself (its SPI0 bus, DC, RST, BL and eight
// buttons), so the roster is the other 12.
const fixturePanel = "waveshare-1.3hat"

// fixtureStates is what each of those 12 pins is doing: I2C1 and UART0 up
// (not settable), an output cyberhud set HIGH, a heartbeat LED another
// program blinks, an output the kernel's gpio-leds driver holds, an input
// cyberhud set with a pull-up, and idle pins ready to be set.
var fixtureStates = map[int]gpiomgr.PinState{
	2:  {Mode: gpiomgr.ModeAlt, Func: "I2C1_SDA"},
	3:  {Mode: gpiomgr.ModeAlt, Func: "I2C1_SCL"},
	14: {Mode: gpiomgr.ModeAlt, Func: "UART0_TX"},
	15: {Mode: gpiomgr.ModeAlt, Func: "UART0_RX"},
	4:  {Mode: gpiomgr.ModeOutput, Func: "Out", Level: true, Held: true},
	17: {Mode: gpiomgr.ModeOutput, Func: "Out", Level: true, Activity: gpiomgr.Cycling, Rate: 1, Owner: gpiomgr.ExternalOwner},
	22: {Mode: gpiomgr.ModeOutput, Func: "Out", Owner: "gpio-leds"},
	23: {Mode: gpiomgr.ModeInput, Func: "In", Level: true, Pull: gpio.PullUp, Held: true},
}

// fakeManager is a deterministic GPIO manager: the fixture roster, which
// Configure changes as the real one would, refusing a pin with an owner.
type fakeManager struct{ pins map[int]gpiomgr.PinState }

func newFakeManager() *fakeManager {
	def, err := panels.Get(fixturePanel)
	if err != nil {
		panic(err)
	}
	m := &fakeManager{pins: map[int]gpiomgr.PinState{}}
	for _, p := range gpiomgr.New(def.ClaimedPins()...).Snapshot() {
		if f, ok := fixtureStates[p.Number]; ok {
			f.Number, f.Name = p.Number, p.Name
			p = f
		}
		m.pins[p.Number] = p
	}
	return m
}

func (m *fakeManager) Snapshot() []gpiomgr.PinState {
	out := make([]gpiomgr.PinState, 0, len(m.pins))
	for _, p := range m.pins {
		out = append(out, p)
	}
	return out
}

func (m *fakeManager) Configure(pin int, f gpiomgr.Function) error {
	p, ok := m.pins[pin]
	if !ok {
		return gpiomgr.ErrNotManaged
	}
	if p.Owner != "" {
		return gpiomgr.ErrControlled{Pin: pin, Owner: p.Owner}
	}
	p.Func, p.Held = "", f != gpiomgr.FuncIdle
	switch f {
	case gpiomgr.FuncOutLow, gpiomgr.FuncOutHigh:
		p.Mode, p.Level = gpiomgr.ModeOutput, f == gpiomgr.FuncOutHigh
	case gpiomgr.FuncInPullUp:
		p.Mode, p.Pull, p.Level = gpiomgr.ModeInput, gpio.PullUp, true
	case gpiomgr.FuncInPullDown:
		p.Mode, p.Pull, p.Level = gpiomgr.ModeInput, gpio.PullDown, false
	case gpiomgr.FuncInFloat:
		p.Mode, p.Pull = gpiomgr.ModeInput, gpio.Float
	default:
		p.Mode, p.Pull, p.Level = gpiomgr.ModeUnknown, gpio.PullNoChange, false
	}
	m.pins[pin] = p
	return nil
}

// framesPerStep paces the story GIF: a key press every half second at 33 ms
// frames.
const framesPerStep = 15

// story is the GIF's key presses, one every framesPerStep frames: from GPIO4
// (an output cyberhud set HIGH) it is toggled LOW and back; the cursor moves
// on to GPIO7, idle, which is stepped through output LOW and HIGH to an input
// with a pull-up; then down through GPIO9, 12 and 18 to GPIO23, skipping the
// heartbeat on GPIO17 and the gpio-leds output on GPIO22, which other things
// control.
var story = []action.ID{
	"", actToggle, actToggle, actNextRow, actNextFunction, actNextFunction,
	actNextFunction, "", actNextRow, actNextRow, actNextRow, actNextRow, "", "",
}

// snapshotMode is gpio_control's snapshots: every style over the fixture
// roster, with the cursor on the first pin it can set, and the story on the
// square median panel as a GIF.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "gpio-control",
		Styles: snapshot.FromRegistry(Registry()),
		// By name: the named "grid" style is drawn on a full color panel.
		Category: func(s snapshot.StyleInfo) snapshot.DisplayCategory { return snapshot.CategoryForName(s.Name) },
		Reset:    func() { source.SetGPIOControlManager(newFakeManager()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			p := DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { SetPolicy(p) }
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerStep * len(story)),
			snapshot.WithReset(func() { source.SetGPIOControlManager(newFakeManager()) }),
			snapshot.WithPreRender(func() { SetPolicy(DefaultPolicy()) }),
			snapshot.WithActions(func(frame int) []action.ID {
				if frame%framesPerStep != 0 {
					return nil
				}
				if a := story[min(frame/framesPerStep, len(story)-1)]; a != "" {
					return []action.ID{a}
				}
				return nil
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
