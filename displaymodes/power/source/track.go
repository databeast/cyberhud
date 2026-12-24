package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

const (
	// SampleInterval is how often the background sampler reads the host.
	SampleInterval = 2 * time.Second
	// HistoryWindow is how far back the battery voltage history reaches.
	HistoryWindow = 10 * time.Minute
	// MaxEvents is how many power events are kept, newest first.
	MaxEvents = 64

	// trendSpan is how far apart the two averages compared for the trend are:
	// the most recent readings against those a minute before.
	trendSpan = time.Minute
	// trendSamples is how many readings each of those averages takes.
	trendSamples = 5
	// trendDeadband is the voltage change under which a battery is steady.
	trendDeadband host.Volts = 0.01
)

// Reading is one raw read of the host, before the mode folds it into a
// [Snapshot].
type Reading struct {
	At time.Time

	Throttle    host.Throttle
	HasThrottle bool

	Supplies []host.PowerSupply

	// Records are the kernel log messages logged since the previous reading.
	Records []host.KernelRecord
	// LogReadable is true when the kernel log could be opened.
	LogReadable bool
}

// tracker carries what a sequence of readings adds up to: the event list and
// the battery voltage history. It is not safe for concurrent use.
type tracker struct {
	events      []host.PowerEvent // newest first
	history     []host.Volts      // oldest first
	logReadable bool
}

// update folds one reading, and the gauge reading taken with it (nil when no
// gauge is wired or its read failed), into a snapshot.
func (t *tracker) update(r Reading, gaugeName string, g *GaugeReading) Snapshot {
	t.logReadable = r.LogReadable
	for _, rec := range r.Records {
		if ev, ok := host.ClassifyPowerEvent(rec); ok {
			t.events = append([]host.PowerEvent{ev}, t.events...)
		}
	}
	if len(t.events) > MaxEvents {
		t.events = t.events[:MaxEvents]
	}

	bat, others := batteryOf(r.Supplies, gaugeName, g)
	if bat.HasVoltage {
		t.history = append(t.history, bat.Voltage)
		if slots := int(HistoryWindow / SampleInterval); len(t.history) > slots {
			t.history = t.history[len(t.history)-slots:]
		}
	} else {
		t.history = nil
	}
	bat.History = append([]host.Volts(nil), t.history...)
	bat.Trend = trendOf(t.history)
	if bat.State == StateUnknown {
		bat.State = stateFromTrend(bat.Trend)
	}

	return Snapshot{
		OK:          true,
		At:          r.At,
		Throttle:    r.Throttle,
		HasThrottle: r.HasThrottle,
		Supplies:    others,
		Battery:     bat,
		LogReadable: t.logReadable,
		Events:      append([]host.PowerEvent(nil), t.events...),
	}
}

// batteryOf picks the battery out of a reading: the gauge's when one answered,
// else the first kernel power supply of battery kind. It returns the supplies
// that are not that battery.
func batteryOf(supplies []host.PowerSupply, gaugeName string, g *GaugeReading) (Battery, []host.PowerSupply) {
	var others []host.PowerSupply
	var picked *host.PowerSupply
	for i := range supplies {
		s := supplies[i]
		if s.Kind == host.SupplyBattery && picked == nil {
			picked = &supplies[i]
			continue
		}
		others = append(others, s)
	}

	if g != nil {
		b := Battery{
			Present: true, Name: gaugeName,
			Voltage: g.Voltage, HasVoltage: true,
			Charge: g.Charge, HasCharge: g.HasCharge,
			Current: g.Current, HasCurrent: g.HasCurrent,
		}
		if !b.HasCharge {
			b.Charge, b.HasCharge, b.Derived = ChargeFromVoltage(g.Voltage), true, true
		}
		return b, others
	}
	if picked == nil {
		return Battery{}, others
	}
	return Battery{
		Present: true, Name: picked.Name,
		Voltage: picked.Voltage, HasVoltage: picked.HasVoltage,
		Charge: picked.Capacity, HasCharge: picked.HasCapacity,
		Current: picked.Current, HasCurrent: picked.HasCurrent,
		State: stateFromStatus(picked.Status),
	}, others
}

// stateFromStatus maps the kernel's power_supply status string.
func stateFromStatus(s string) BatteryState {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "charging":
		return StateCharging
	case "discharging":
		return StateDischarging
	case "full":
		return StateFull
	default:
		return StateUnknown
	}
}

// stateFromTrend is the state a voltage trend implies, for a battery whose
// source does not say.
func stateFromTrend(t Trend) BatteryState {
	switch t {
	case TrendRising:
		return StateCharging
	case TrendFalling:
		return StateDischarging
	default:
		return StateUnknown
	}
}

// trendOf compares the mean of the latest readings with the mean of those a
// minute earlier. It is steady until the history reaches back that far.
func trendOf(h []host.Volts) Trend {
	gap := int(trendSpan / SampleInterval)
	if len(h) < gap+trendSamples {
		return TrendSteady
	}
	recent := mean(h[len(h)-trendSamples:])
	earlier := mean(h[len(h)-gap-trendSamples : len(h)-gap])
	switch d := recent - earlier; {
	case d > trendDeadband:
		return TrendRising
	case d < -trendDeadband:
		return TrendFalling
	default:
		return TrendSteady
	}
}

func mean(v []host.Volts) host.Volts {
	var sum host.Volts
	for _, x := range v {
		sum += x
	}
	return sum / host.Volts(len(v))
}
