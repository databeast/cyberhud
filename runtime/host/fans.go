package host

// RPM is a fan's measured rotation speed, in revolutions per minute.
type RPM int

// DutyCycle is the PWM drive applied to a fan, as a fraction [0,1] of full.
type DutyCycle float64

// CoolingLevel is a thermal cooling device's current state out of its
// maximum: the kernel's own discrete fan step (0 is off).
type CoolingLevel struct {
	Cur, Max int
}

// Fraction returns the level as a fraction [0,1] of its maximum. Zero when
// the maximum is not positive.
func (l CoolingLevel) Fraction() float64 {
	if l.Max <= 0 || l.Cur <= 0 {
		return 0
	}
	if l.Cur >= l.Max {
		return 1
	}
	return float64(l.Cur) / float64(l.Max)
}

// FanSource says which kernel interface a fan was found through.
type FanSource int

const (
	// FanHwmon is a hardware-monitor fan (/sys/class/hwmon): a measured RPM,
	// and a PWM duty when the chip exposes one.
	FanHwmon FanSource = iota
	// FanCoolingDevice is a thermal cooling device of fan type
	// (/sys/class/thermal/cooling_device*): a discrete level, and the thermal
	// zones that drive it.
	FanCoolingDevice
)

// Fan is one fan on the host. A fan the kernel exposes through both
// interfaces (a Raspberry Pi 5 Active Cooler is a pwm-fan cooling device and a
// pwmfan hwmon chip on the same platform device) is reported once, with both
// halves filled in.
//
// Each reading is optional; the Has* fields say which are present.
type Fan struct {
	// Name is the kernel's own name for the fan: the hwmon fanN_label, else
	// "<chip> fanN", else the cooling device's type.
	Name   string
	Source FanSource

	RPM    RPM
	HasRPM bool

	Duty    DutyCycle
	HasDuty bool

	Level    CoolingLevel
	HasLevel bool

	// Zones are the IDs of the thermal zones bound to this fan's cooling
	// device (thermal_zoneN/cdevM links), ascending. Empty for a fan known
	// only through hwmon.
	Zones []int
}
