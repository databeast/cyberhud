package source

import "github.com/databeast/cyberhud/runtime/host"

// lipoPoint is one point of the open-circuit discharge curve of a single
// LiPo cell.
type lipoPoint struct {
	v host.Volts
	p host.Percent
}

// lipoCurve is a 1S LiPo's resting voltage against charge, from full to empty.
// Under load a cell reads lower than its curve, so a derived percentage runs
// a little pessimistic while the host is drawing power.
var lipoCurve = []lipoPoint{
	{4.20, 100}, {4.15, 95}, {4.11, 90}, {4.08, 85}, {4.02, 80},
	{3.98, 75}, {3.95, 70}, {3.91, 65}, {3.87, 60}, {3.85, 55},
	{3.84, 50}, {3.82, 45}, {3.80, 40}, {3.79, 35}, {3.77, 30},
	{3.75, 25}, {3.73, 20}, {3.71, 15}, {3.69, 10}, {3.61, 5},
	{3.27, 0},
}

// ChargeFromVoltage is the state of charge of a single LiPo cell at v, read
// off the built-in discharge curve and interpolated between its points.
// Voltages beyond either end are clamped to 100 and 0.
func ChargeFromVoltage(v host.Volts) host.Percent {
	if v >= lipoCurve[0].v {
		return 100
	}
	last := lipoCurve[len(lipoCurve)-1]
	if v <= last.v {
		return 0
	}
	for i := 1; i < len(lipoCurve); i++ {
		hi, lo := lipoCurve[i-1], lipoCurve[i]
		if v >= lo.v {
			frac := float64(v-lo.v) / float64(hi.v-lo.v)
			return lo.p + host.Percent(frac*float64(hi.p-lo.p)+0.5)
		}
	}
	return 0
}
