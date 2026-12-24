package host

import (
	"strconv"
	"strings"
)

// Volts is an electrical potential, in volts.
type Volts float64

// Amps is an electrical current, in amperes. The sign follows the kernel's
// current_now: most drivers report discharge as positive, some as negative.
type Amps float64

// Percent is a whole-number percentage [0,100].
type Percent int

// SupplyKind is the kernel's classification of a power supply.
type SupplyKind int

// The supply kinds, from /sys/class/power_supply/<name>/type.
const (
	SupplyOther SupplyKind = iota
	SupplyMains
	SupplyUSB
	SupplyBattery
	SupplyUPS
)

// String renders a kind as a short label.
func (k SupplyKind) String() string {
	switch k {
	case SupplyMains:
		return "mains"
	case SupplyUSB:
		return "usb"
	case SupplyBattery:
		return "battery"
	case SupplyUPS:
		return "ups"
	default:
		return "other"
	}
}

// parseSupplyKind maps the kernel's type string ("Mains", "USB", "USB_PD",
// "Battery", "UPS") to a kind.
func parseSupplyKind(s string) SupplyKind {
	s = strings.ToLower(strings.TrimSpace(s))
	switch {
	case s == "mains":
		return SupplyMains
	case s == "usb" || strings.HasPrefix(s, "usb_"):
		return SupplyUSB
	case s == "battery":
		return SupplyBattery
	case s == "ups":
		return SupplyUPS
	default:
		return SupplyOther
	}
}

// PowerSupply is one entry of the kernel's power_supply class: a mains
// adapter, a USB source, or a battery or UPS HAT whose driver exposes a
// fuel gauge. Each reading is optional; the Has* fields say which are present.
//
// A Raspberry Pi exposes none of these on its own: they appear only when a
// UPS or battery HAT brings a kernel driver.
type PowerSupply struct {
	Name   string
	Kind   SupplyKind
	Status string // "Charging", "Discharging", "Full", ...

	Online    bool
	HasOnline bool

	Capacity    Percent
	HasCapacity bool

	Voltage    Volts
	HasVoltage bool

	Current    Amps
	HasCurrent bool
}

// Throttle is the Raspberry Pi firmware's get_throttled bit field: the low 16
// bits say what is happening now, the high 16 bits what has happened since
// boot.
type Throttle uint32

// The condition bits of a Throttle, in the "now" half. Shift them left by
// [ThrottleSinceShift] for the matching "since boot" bit.
const (
	// ThrottleUndervoltage is a supply voltage below the firmware's minimum.
	ThrottleUndervoltage Throttle = 1 << 0
	// ThrottleFreqCapped is the ARM clock held below its maximum.
	ThrottleFreqCapped Throttle = 1 << 1
	// ThrottleThrottled is the SoC throttled to protect itself.
	ThrottleThrottled Throttle = 1 << 2
	// ThrottleSoftTempLimit is the soft temperature limit active.
	ThrottleSoftTempLimit Throttle = 1 << 3

	// ThrottleSinceShift is how far a condition bit moves to become its
	// "has occurred since boot" bit.
	ThrottleSinceShift = 16
)

// Active reports whether every condition in c is happening now.
func (t Throttle) Active(c Throttle) bool { return t&c == c }

// Occurred reports whether every condition in c has happened since boot,
// including any still happening.
func (t Throttle) Occurred(c Throttle) bool {
	c <<= ThrottleSinceShift
	return t&c == c
}

// ParseThrottle parses the get_throttled attribute: hexadecimal, with or
// without a 0x prefix.
func ParseThrottle(s string) (Throttle, bool) {
	s = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(s)), "0x")
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, false
	}
	return Throttle(v), true
}
