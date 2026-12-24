package source

import "github.com/databeast/cyberhud/runtime/host"

// FanStopped reports whether the fan is not turning. A fan with a measured
// RPM is stopped at zero; one with only a duty or a cooling level is stopped
// when that is zero. A fan with no reading at all is not called stopped.
func FanStopped(f host.Fan) bool {
	switch {
	case f.HasRPM:
		return f.RPM <= 0
	case f.HasDuty:
		return f.Duty <= 0
	case f.HasLevel:
		return f.Level.Cur <= 0
	}
	return false
}

// FanPercent is how hard the fan is driven, 0 to 100: its PWM duty, else its
// cooling level as a share of the maximum. It reports false when the fan has
// neither, which is a fan that reports only an RPM.
func FanPercent(f host.Fan) (int, bool) {
	switch {
	case f.HasDuty:
		return clampPercent(float64(f.Duty) * 100), true
	case f.HasLevel && f.Level.Max > 0:
		return clampPercent(f.Level.Fraction() * 100), true
	}
	return 0, false
}

func clampPercent(p float64) int {
	switch {
	case p < 0:
		return 0
	case p > 100:
		return 100
	}
	return int(p + 0.5)
}

// Visual spin rates, in turns per second. A fan's real speed (tens of turns
// per second) aliases against any frame rate a panel has, so the icon turns
// at a rate that only orders the fans: slowest for a fan barely running,
// fastest at full drive.
const (
	minSpinTurns = 0.3
	maxSpinTurns = 1.5

	// fullRPM is the speed the icon treats as full drive for a fan that
	// reports an RPM and no duty or level.
	fullRPM = 5000
)

// FanSpin is how fast the fan's icon turns, in turns per second: zero for a
// stopped fan, else between minSpinTurns and maxSpinTurns by how hard the fan
// is driven (its percent, else its RPM against fullRPM).
func FanSpin(f host.Fan) float64 {
	if FanStopped(f) {
		return 0
	}
	var load float64
	if pct, ok := FanPercent(f); ok {
		load = float64(pct) / 100
	} else if f.HasRPM {
		load = float64(f.RPM) / fullRPM
	}
	load = min(max(load, 0), 1)
	return minSpinTurns + (maxSpinTurns-minSpinTurns)*load
}
