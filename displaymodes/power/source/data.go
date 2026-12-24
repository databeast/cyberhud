package source

import (
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// Trend is the direction a battery's voltage has moved over the last minute.
type Trend int

// The trends.
const (
	TrendSteady Trend = iota
	TrendRising
	TrendFalling
)

// String renders a trend as a short word.
func (t Trend) String() string {
	switch t {
	case TrendRising:
		return "rising"
	case TrendFalling:
		return "falling"
	default:
		return "steady"
	}
}

// BatteryState is what a battery is doing.
type BatteryState int

// The battery states.
const (
	StateUnknown BatteryState = iota
	StateCharging
	StateDischarging
	StateFull
)

// String renders a state as a short word.
func (s BatteryState) String() string {
	switch s {
	case StateCharging:
		return "charging"
	case StateDischarging:
		return "discharging"
	case StateFull:
		return "full"
	default:
		return "unknown"
	}
}

// Battery is the battery the host runs from: a UPS or battery HAT the kernel
// has a driver for, or an external gauge wired to the Pi (see [Gauge]). Each
// reading is optional; the Has* fields say which are present.
type Battery struct {
	// Present is true when any battery was read.
	Present bool
	// Name is the kernel's power-supply name or the gauge chip's name.
	Name string

	Voltage    host.Volts
	HasVoltage bool

	// Charge is the state of charge. Derived says it was computed from the
	// voltage with the built-in LiPo curve rather than reported by the source.
	Charge    host.Percent
	HasCharge bool
	Derived   bool

	Current    host.Amps
	HasCurrent bool

	State BatteryState
	Trend Trend

	// History is the voltage readings over [HistoryWindow], oldest first,
	// one per [SampleInterval]. Empty when the battery reports no voltage.
	History []host.Volts
}

// Snapshot is one sample of the host's power state.
type Snapshot struct {
	// OK is true once the first reading has been taken.
	OK bool
	// At is when the sample was taken.
	At time.Time

	// Throttle is the Raspberry Pi firmware's throttle flags; HasThrottle is
	// false on a host without them.
	Throttle    host.Throttle
	HasThrottle bool

	// Supplies are the kernel's power supplies that are not the battery:
	// mains adapters and USB sources.
	Supplies []host.PowerSupply

	Battery Battery

	// LogReadable is true when the kernel log is being read, which is what
	// Events depends on.
	LogReadable bool
	// Events are the power events in the kernel log, newest first, at most
	// [MaxEvents].
	Events []host.PowerEvent
}

// Gauge is an external battery gauge: a chip on I2C or SPI that measures the
// cell the host runs from.
type Gauge interface {
	// Name is the chip's name, for display.
	Name() string
	// Read takes one measurement.
	Read() (GaugeReading, error)
	// Close releases the chip's bus.
	Close() error
}

// GaugeReading is one measurement from a [Gauge]. A raw ADC reports only
// Voltage; the mode derives the charge. A fuel gauge reports Charge as well.
type GaugeReading struct {
	Voltage host.Volts

	Charge    host.Percent
	HasCharge bool

	Current    host.Amps
	HasCurrent bool
}
