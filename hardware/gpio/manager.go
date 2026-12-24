// Package gpio manages the general-purpose I/O pins exposed on the Adafruit
// Cyberdeck HAT 40-pin GPIO breakout header.
//
// It tracks the current mode (input/output) and state (high/low) of each
// configurable pin and exposes a snapshot for the GPIO display modes.
package gpio

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/conn/v3/gpio/gpioreg"
)

// PinMode describes how a GPIO pin is currently configured.
type PinMode uint8

const (
	ModeUnknown PinMode = iota
	ModeInput
	ModeOutput
	ModeAlt // ALT function (SPI, I2C, UART, PWM, …)
)

func (m PinMode) String() string {
	switch m {
	case ModeInput:
		return "IN"
	case ModeOutput:
		return "OUT"
	case ModeAlt:
		return "ALT"
	default:
		return "???"
	}
}

// PinState holds the last-known state for a single GPIO pin.
type PinState struct {
	Number int
	Name   string
	Mode   PinMode
	Level  gpio.Level

	// Func is the pin's current hardware function as reported by the driver
	// (periph pin.Func), e.g. "SPI0_MOSI", "I2C1_SDA", "UART0_TX", "In", "Out",
	// or "" when unknown/unavailable (non-RPi host). Unlike Mode — which
	// collapses every alternate function to the single ModeAlt bucket — Func
	// preserves WHICH peripheral an ALT pin is serving, so consumers can group
	// pins belonging to the same bus (SPI0, I2C1, …) into one logical entity.
	Func string

	// Activity is whether a digital pin holds its level or keeps changing it,
	// and Rate how fast a cycling pin cycles. Both come from the sampler (see
	// Manager.Start); a bus pin is always Steady.
	Activity Activity
	Rate     Hertz

	// HighShare is the share of the sampler's last ActivityWindow the pin
	// spent HIGH. For a bus pin it measures use: SPI chip selects and the
	// I2C and UART lines idle HIGH, so the share LOW is how busy they were;
	// a PWM output's share HIGH is its duty cycle. It is a statistical
	// estimate from SampleInterval samples, not a count of transfers.
	HighShare Share

	// Shared reports a pin of a bus the display panel also uses (a display
	// on I2C1): the pin is still the user's bus, but not the user's alone.
	Shared bool

	// Pull is an input's pull, when known: one cyberhud set, or the bias the
	// kernel reports for a line in use. PullNoChange is unknown.
	Pull gpio.Pull

	// Held reports a pin cyberhud holds through the kernel, having
	// configured it. Owner names whatever else controls the pin, and is ""
	// when nothing does: a kernel consumer (a program, or a driver such as
	// gpio-leds) holding its line, or ExternalOwner when the pin was seen
	// changing without cyberhud changing it. cyberhud refuses to change a pin
	// with an Owner.
	Held  bool
	Owner string
}

// Share is a fraction from 0 to 1.
type Share float64

// Percent is the share as a whole percentage.
func (s Share) Percent() int { return int(float64(s)*100 + 0.5) }

// Activity is how a digital pin's level behaves over the sampler's window.
type Activity uint8

const (
	// Steady is a pin holding one level: its Level is what it is doing.
	Steady Activity = iota
	// Cycling is a pin that keeps changing level (a blinking LED, a pulse
	// train): its Level at any instant means nothing, its Rate does.
	Cycling
)

// Hertz is a frequency in cycles a second.
type Hertz float64

// BusGroup returns the bus/peripheral family a pin belongs to, derived from
// Func, or "" when the pin is not serving a recognized multi-pin bus.
//
// The family is the Func prefix up to the first underscore for known bus
// peripherals (SPI, I2C, UART, PWM, PCM, GPCLK, SMI). For example "SPI0_MOSI"
// and "SPI0_SCLK" both return "SPI0", so a consumer can collapse every pin of
// one bus into a single row. Plain digital functions ("In", "Out") and
// unrecognized values return "" — those are standalone pins, displayed
// individually.
func (p PinState) BusGroup() string {
	return busFamily(p.Func)
}

// busFamily extracts the bus/peripheral group name from a periph function
// string. It returns the portion before the first underscore when that portion
// names a known multi-pin bus, else "".
func busFamily(fn string) string {
	if fn == "" {
		return ""
	}
	i := strings.IndexByte(fn, '_')
	if i <= 0 {
		return "" // no underscore → plain function like "In"/"Out"/"Low"/"High"
	}
	prefix := fn[:i]
	// Recognize known bus/peripheral families. The trailing digits (bus index)
	// are part of the group name so SPI0 and SPI1 stay distinct.
	for _, fam := range []string{"SPI", "I2C", "I2S", "UART", "PWM", "PCM", "GPCLK", "SMI", "DPI", "SD", "PIO"} {
		if strings.HasPrefix(prefix, fam) {
			return prefix
		}
	}
	return ""
}

func (p PinState) String() string {
	if p.Mode == ModeUnknown {
		return fmt.Sprintf("%-2d --", p.Number)
	}
	return fmt.Sprintf("%-2d %-3s %s", p.Number, p.Mode.String(), p.LevelLabel())
}

// LevelLabel is what a digital pin's level reads as: "HI" or "LO", or for a
// cycling pin its rate, e.g. "~2Hz".
func (p PinState) LevelLabel() string {
	if p.Activity == Cycling {
		return p.Rate.String()
	}
	if p.Level {
		return "HI"
	}
	return "LO"
}

// String is the rate as a short label: "~2Hz", "~0.5Hz", or ">10Hz" above
// what the sampler can measure reliably.
func (h Hertz) String() string {
	switch {
	case h > MaxMeasuredRate:
		return fmt.Sprintf(">%dHz", int(MaxMeasuredRate))
	case h >= 1:
		return fmt.Sprintf("~%dHz", int(h+0.5))
	default:
		return fmt.Sprintf("~%.1fHz", float64(h))
	}
}

// Manager tracks the user-accessible GPIO pins on the Cyberdeck HAT breakout.
// Pins used by the display HAT itself are excluded.
type Manager struct {
	mu   sync.RWMutex
	pins map[int]*managedPin
	// panel are the display panel's own pins, watched but never driven.
	panel map[int]*managedPin
	// stop ends the sampler; nil while it is not running.
	stop chan struct{}
	done chan struct{}
	// ownersAt is when the sampler last asked the kernel who holds the
	// lines.
	ownersAt time.Time
}

type managedPin struct {
	state PinState
	// line is the pin's kernel GPIO line, through which cyberhud configures
	// it; nil on a host without one, where out and in (periph's own pin) are
	// used instead.
	line kernelLine
	out  gpio.PinOut
	in   gpio.PinIn
	// held is set while cyberhud holds the pin's kernel line.
	held bool
	// foreignUntil is until when the pin counts as driven by something else,
	// after the sampler saw it change without cyberhud changing it.
	foreignUntil time.Time
	// reader reads the pin from the SoC's registers, nil when the host has no
	// way to read it without disturbing it (see pinReader).
	reader pinReader

	// configured is set once cyberhud itself configures the pin, which makes
	// an input pin in use even while it holds still.
	configured bool
	// sampled is set by the first sample, so the first one records no edge.
	sampled bool
	// active is set once the pin has changed level, which makes an input pin
	// in use: an input never touched since power-up holds still.
	active bool
	// edges are the instants the sampler saw the level change, within the
	// activity window.
	edges []time.Time
	// history is the levels of the last activity window's samples, oldest
	// overwritten first, and highs how many of them are HIGH.
	history []bool
	next    int
	highs   int
}

// readFunc returns the pin's current function string, or "" when it cannot be
// read without disturbing the pin (see pinReader).
func (mp *managedPin) readFunc() string {
	if mp.reader == nil {
		return ""
	}
	_, fn, _ := mp.reader.read()
	return fn
}

// headerPins lists every BCM GPIO on the 40-pin header that a HAT can use:
// GPIO0 and GPIO1 are the HAT ID EEPROM bus, so they are left out.
var headerPins = []int{
	2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21,
	22, 23, 24, 25, 26, 27,
}

// outputOf returns the PinOut interface of p, or nil if p does not implement PinOut.
func outputOf(p gpio.PinIO) gpio.PinOut {
	out, _ := p.(gpio.PinOut)
	return out
}

// inputOf returns the PinIn interface of p, or nil if p does not implement PinIn.
func inputOf(p gpio.PinIO) gpio.PinIn {
	in, _ := p.(gpio.PinIn)
	return in
}

// New creates a Manager over every header GPIO except the claimed ones: the
// pins the connected display panel itself uses (its control lines, SPI bus and
// inputs; see panels.Definition.ClaimedPins). A claimed pin is not among the
// user's pins, so no mode lists it there and none can drive it; the sampler
// still watches it, read-only, for PanelSnapshot.
func New(claimed ...int) *Manager {
	taken := make(map[int]bool, len(claimed))
	for _, num := range claimed {
		taken[num] = true
	}
	m := &Manager{pins: make(map[int]*managedPin), panel: make(map[int]*managedPin)}
	for _, num := range headerPins {
		if taken[num] {
			continue
		}
		m.pins[num] = newManagedPin(num, true)
	}
	for num := range taken {
		// The panel's own pins: watched, never driven. They are in use by
		// definition, so an input among them is an input even while still.
		entry := newManagedPin(num, false)
		entry.configured = true
		m.panel[num] = entry
	}
	return m
}

// newManagedPin is pin num, read as it is right now (whoever configured it;
// the sampler keeps it current from here on). drivable gives it periph's
// handles, for SetOutput and SetInput; a pin the manager only watches has
// none.
func newManagedPin(num int, drivable bool) *managedPin {
	name := fmt.Sprintf("GPIO%d", num)
	p := gpioreg.ByName(name)
	entry := &managedPin{state: PinState{Number: num, Name: name, Mode: ModeUnknown}}
	if drivable {
		if k := headerKernel(); k != nil {
			entry.line = k.line(num)
		}
		if p != nil {
			entry.out = outputOf(p)
			entry.in = inputOf(p)
		}
	}
	entry.reader = readerFor(p, num)
	now := time.Now()
	entry.sample(now)
	if drivable {
		entry.checkOwner(headerKernel(), now)
	}
	return entry
}

// PanelSnapshot returns the current state of the display panel's own pins
// (see New), by pin number. They are watched read-only: nothing drives them
// but the panel's driver.
func (m *Manager) PanelSnapshot() []PinState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]PinState, 0, len(m.panel))
	for _, p := range m.panel {
		out = append(out, p.state)
	}
	sortPinStates(out)
	return out
}

// MarkShared marks pins of a bus the display panel shares (see
// panels.Definition.SharedPins), so their state says so. Pins the manager
// does not track are ignored.
func (m *Manager) MarkShared(pins ...int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, n := range pins {
		if p, ok := m.pins[n]; ok {
			p.state.Shared = true
		}
	}
}

// Snapshot returns the current state of all managed pins.
func (m *Manager) Snapshot() []PinState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]PinState, 0, len(m.pins))
	for _, p := range m.pins {
		out = append(out, p.state)
	}
	// Sort by pin number for deterministic ordering.
	sortPinStates(out)
	return out
}

// Configure sets pinNum to f, at once, through the pin's kernel GPIO line:
// an output or input requests the line (so the kernel knows cyberhud holds
// it, and refuses it to anyone else), idle makes the pin a floating input and
// releases the line. A pin something else controls (see PinState.Owner) is
// refused with ErrControlled, and so is one the kernel refuses to hand over.
func (m *Manager) Configure(pinNum int, f Function) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.pins[pinNum]
	if !ok {
		return fmt.Errorf("%w: %d", ErrNotManaged, pinNum)
	}
	if p.state.Owner != "" {
		return ErrControlled{Pin: pinNum, Owner: p.state.Owner}
	}
	switch f {
	case FuncOutLow, FuncOutHigh:
		level := gpio.Level(f == FuncOutHigh)
		if err := p.output(level); err != nil {
			return err
		}
		p.state.Mode, p.state.Level, p.state.Pull = ModeOutput, level, gpio.PullNoChange
		p.configured = true
	case FuncInPullUp, FuncInPullDown, FuncInFloat:
		pull := map[Function]gpio.Pull{FuncInPullUp: gpio.PullUp, FuncInPullDown: gpio.PullDown, FuncInFloat: gpio.Float}[f]
		level, err := p.input(pull)
		if err != nil {
			return err
		}
		p.state.Mode, p.state.Level, p.state.Pull = ModeInput, level, pull
		p.configured = true
	default:
		// Idle: leave the pin a floating input, the least it can drive, then
		// let go of it.
		if _, err := p.input(gpio.Float); err != nil {
			return err
		}
		if p.line != nil {
			p.line.Close()
		}
		p.held, p.configured, p.active = false, false, false
		p.state.Mode, p.state.Pull = ModeUnknown, gpio.PullNoChange
	}
	p.state.Held = p.held
	p.state.Func = p.readFunc()
	return nil
}

// output drives the pin to level through its kernel line, or periph's pin on
// a host without one.
func (mp *managedPin) output(level gpio.Level) error {
	switch {
	case mp.line != nil:
		if err := mp.line.Out(level); err != nil {
			return fmt.Errorf("gpio: pin %d: %w", mp.state.Number, err)
		}
		mp.held = true
	case mp.out != nil:
		if err := mp.out.Out(level); err != nil {
			return err
		}
	default:
		return fmt.Errorf("gpio: pin %d does not support output", mp.state.Number)
	}
	return nil
}

// input makes the pin an input with pull through its kernel line, or
// periph's pin on a host without one, and reads its level.
func (mp *managedPin) input(pull gpio.Pull) (gpio.Level, error) {
	switch {
	case mp.line != nil:
		if err := mp.line.In(pull, gpio.NoEdge); err != nil {
			return gpio.Low, fmt.Errorf("gpio: pin %d: %w", mp.state.Number, err)
		}
		mp.held = true
		return mp.line.Read(), nil
	case mp.in != nil:
		if err := mp.in.In(pull, gpio.NoEdge); err != nil {
			return gpio.Low, err
		}
		return mp.in.Read(), nil
	default:
		return gpio.Low, fmt.Errorf("gpio: pin %d does not support input", mp.state.Number)
	}
}

// SetOutput configures pinNum as an output and drives it to level (see
// Configure).
func (m *Manager) SetOutput(pinNum int, level gpio.Level) error {
	f := FuncOutLow
	if level {
		f = FuncOutHigh
	}
	return m.Configure(pinNum, f)
}

// SetInput configures pinNum as an input with the given pull direction (see
// Configure); a pull of PullNoChange is a floating input.
func (m *Manager) SetInput(pinNum int, pull gpio.Pull) error {
	f := FuncInFloat
	switch pull {
	case gpio.PullUp:
		f = FuncInPullUp
	case gpio.PullDown:
		f = FuncInPullDown
	}
	return m.Configure(pinNum, f)
}

// Read refreshes the level of an input pin cyberhud configured.
func (m *Manager) Read(pinNum int) (gpio.Level, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	p, ok := m.pins[pinNum]
	if !ok {
		return gpio.Low, fmt.Errorf("gpio: pin %d is not managed", pinNum)
	}
	if p.state.Mode != ModeInput || !p.configured {
		return gpio.Low, fmt.Errorf("gpio: pin %d is not configured as input", pinNum)
	}
	var lvl gpio.Level
	switch {
	case p.line != nil && p.held:
		lvl = p.line.Read()
	case p.in != nil:
		lvl = p.in.Read()
	default:
		return gpio.Low, fmt.Errorf("gpio: pin %d is not configured as input", pinNum)
	}
	p.state.Level = lvl
	return lvl, nil
}

// RefreshAll reads the level of every input pin.
func (m *Manager) RefreshAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.pins {
		if p.in != nil && p.state.Mode == ModeInput {
			p.state.Level = p.in.Read()
		}
	}
}

// sortPinStates sorts in place by pin number (simple insertion sort).
func sortPinStates(s []PinState) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j].Number < s[j-1].Number; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
