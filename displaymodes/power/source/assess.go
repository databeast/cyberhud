package source

import (
	"fmt"
	"sort"
	"time"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/runtime/host"
)

// FaultWindow is how long a USB over-current or fault counts as recent.
const FaultWindow = 10 * time.Minute

// criticalCharge is the battery charge at or below which it is critical
// whatever the low-battery threshold.
const criticalCharge host.Percent = 10

// Finding is one thing wrong with the host's power, worst first in the list
// [Assess] returns.
type Finding struct {
	// Text is the finding in full; Short is the form for a narrow panel.
	Text, Short string
	Severity    host.Severity
	// Glyph is the icon that stands for the finding.
	Glyph rune
}

// Assess lists what is wrong with the host's power, worst first. An empty list
// is a healthy host.
func Assess(s Snapshot, lowBattery int) []Finding {
	var out []Finding
	add := func(sev host.Severity, text, short string, glyph rune) {
		out = append(out, Finding{Text: text, Short: short, Severity: sev, Glyph: glyph})
	}

	if s.HasThrottle {
		t := s.Throttle
		switch {
		case t.Active(host.ThrottleUndervoltage):
			add(host.SeverityCritical, "UNDERVOLT NOW", "UV!", font.IconBolt)
		case t.Occurred(host.ThrottleUndervoltage):
			add(host.SeverityWarn, "UNDERVOLT SEEN", "UV", font.IconBolt)
		}
		switch {
		case t.Active(host.ThrottleThrottled):
			add(host.SeverityWarn, "THROTTLED", "THR!", font.IconSpeed)
		case t.Active(host.ThrottleFreqCapped):
			add(host.SeverityWarn, "FREQ CAPPED", "CAP", font.IconSpeed)
		case t.Occurred(host.ThrottleThrottled):
			add(host.SeverityWarn, "THROTTLE SEEN", "THR", font.IconSpeed)
		}
	}

	if b := s.Battery; b.Present && b.HasCharge && b.State != StateCharging {
		switch {
		case b.Charge <= criticalCharge:
			add(host.SeverityCritical, fmt.Sprintf("BATT LOW %d%%", b.Charge), "LOW!", font.IconBatteryAlert)
		case int(b.Charge) <= lowBattery:
			add(host.SeverityWarn, fmt.Sprintf("BATT LOW %d%%", b.Charge), "LOW", font.IconBatteryAlert)
		}
	}

	for _, kind := range []struct {
		kind        host.PowerEventKind
		text, short string
	}{{host.EventUSBOverCurrent, "USB OVERCURRENT", "OC"}, {host.EventUSBFault, "USB FAULT", "USB"}} {
		if recentEvents(s, kind.kind) > 0 {
			add(host.SeverityWarn, kind.text, kind.short, font.IconUsbOff)
		}
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Severity > out[j].Severity })
	return out
}

// recentEvents counts the events of one kind within [FaultWindow] of the
// snapshot.
func recentEvents(s Snapshot, kind host.PowerEventKind) int {
	n := 0
	for _, ev := range s.Events {
		if ev.Kind == kind && s.At.Sub(ev.When) <= FaultWindow {
			n++
		}
	}
	return n
}

// Age renders how long ago something happened as a short ASCII figure:
// "12s", "4m", "3h", "2d".
func Age(d time.Duration) string {
	d = max(d, 0)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d/time.Second))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	default:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	}
}
