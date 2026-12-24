package source

import (
	"fmt"
	"testing"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func TestChargeFromVoltage(t *testing.T) {
	cases := []struct {
		v    host.Volts
		want host.Percent
	}{{4.30, 100}, {4.20, 100}, {3.84, 50}, {3.27, 0}, {3.00, 0}}
	for _, c := range cases {
		if got := ChargeFromVoltage(c.v); got != c.want {
			t.Errorf("ChargeFromVoltage(%.2f) = %d, want %d", c.v, got, c.want)
		}
	}
	last := host.Percent(101)
	for v := host.Volts(4.25); v >= 3.2; v -= 0.01 {
		got := ChargeFromVoltage(v)
		if got > last {
			t.Fatalf("curve not monotonic at %.2fV: %d after %d", v, got, last)
		}
		last = got
	}
}

func TestTrackerEventsNewestFirstAndCapped(t *testing.T) {
	var tr tracker
	snap := tr.update(Reading{At: t0, LogReadable: true, Records: []host.KernelRecord{
		{When: t0.Add(-2 * time.Minute), Message: "hwmon hwmon1: Undervoltage detected!"},
		{When: t0.Add(-time.Minute), Message: "hwmon hwmon1: Voltage normalised"},
		{When: t0, Message: "NET: unrelated"},
	}}, "", nil)
	if len(snap.Events) != 2 || snap.Events[0].Kind != host.EventVoltageNormal || snap.Events[1].Kind != host.EventUndervoltage {
		t.Fatalf("events = %+v, want normal then undervoltage", snap.Events)
	}

	var recs []host.KernelRecord
	for i := 0; i < MaxEvents+10; i++ {
		recs = append(recs, host.KernelRecord{Message: fmt.Sprintf("usb 1-%d: device not accepting address", i)})
	}
	snap = tr.update(Reading{At: t0, LogReadable: true, Records: recs}, "", nil)
	if len(snap.Events) != MaxEvents {
		t.Errorf("events = %d, want capped at %d", len(snap.Events), MaxEvents)
	}
}

func TestTrackerBatteryFromSupply(t *testing.T) {
	var tr tracker
	snap := tr.update(Reading{At: t0, Supplies: []host.PowerSupply{
		{Name: "ups", Kind: host.SupplyBattery, Status: "Charging", Capacity: 80, HasCapacity: true, Voltage: 4.0, HasVoltage: true},
		{Name: "mains", Kind: host.SupplyMains, Online: true, HasOnline: true},
	}}, "", nil)
	b := snap.Battery
	if !b.Present || b.Name != "ups" || b.Charge != 80 || b.Derived || b.State != StateCharging {
		t.Errorf("battery = %+v", b)
	}
	if len(snap.Supplies) != 1 || snap.Supplies[0].Name != "mains" {
		t.Errorf("other supplies = %+v, want the mains adapter only", snap.Supplies)
	}
}

func TestTrackerGaugeDerivesChargeAndTrend(t *testing.T) {
	var tr tracker
	var snap Snapshot
	for i := 0; i < 40; i++ {
		g := &GaugeReading{Voltage: host.Volts(4.0 - 0.002*float64(i))}
		snap = tr.update(Reading{At: t0.Add(time.Duration(i) * SampleInterval)}, "ADS1115", g)
	}
	b := snap.Battery
	if !b.Present || b.Name != "ADS1115" || !b.HasCharge || !b.Derived {
		t.Fatalf("battery = %+v, want a gauge battery with derived charge", b)
	}
	if b.Trend != TrendFalling || b.State != StateDischarging {
		t.Errorf("trend/state = %v/%v, want falling/discharging", b.Trend, b.State)
	}
	if len(b.History) != 40 {
		t.Errorf("history = %d readings, want 40", len(b.History))
	}

	snap = tr.update(Reading{At: t0}, "", nil)
	if snap.Battery.Present || len(snap.Battery.History) != 0 {
		t.Errorf("a lost battery must clear its history: %+v", snap.Battery)
	}
}

func TestAssess(t *testing.T) {
	if f := Assess(Snapshot{OK: true, HasThrottle: true}, 20); len(f) != 0 {
		t.Errorf("healthy host has findings: %+v", f)
	}

	now := Snapshot{OK: true, HasThrottle: true, Throttle: 0x50005}
	f := Assess(now, 20)
	if len(f) == 0 || f[0].Text != "UNDERVOLT NOW" || f[0].Severity != host.SeverityCritical {
		t.Errorf("undervoltage now: %+v", f)
	}

	seen := Snapshot{OK: true, HasThrottle: true, Throttle: 0x50000}
	f = Assess(seen, 20)
	if len(f) == 0 || f[0].Text != "UNDERVOLT SEEN" || f[0].Severity != host.SeverityWarn {
		t.Errorf("undervoltage since boot: %+v", f)
	}

	low := Snapshot{OK: true, Battery: Battery{Present: true, HasCharge: true, Charge: 15, State: StateDischarging}}
	if f = Assess(low, 20); len(f) != 1 || f[0].Severity != host.SeverityWarn {
		t.Errorf("15%% battery at a 20%% threshold: %+v", f)
	}
	low.Battery.State = StateCharging
	if f = Assess(low, 20); len(f) != 0 {
		t.Errorf("a charging battery is not low: %+v", f)
	}

	faults := Snapshot{OK: true, At: t0, LogReadable: true, Events: []host.PowerEvent{
		{When: t0.Add(-time.Minute), Kind: host.EventUSBOverCurrent, Subject: "usb usb1-port2"},
		{When: t0.Add(-time.Hour), Kind: host.EventUSBFault, Subject: "usb 1-1"},
	}}
	f = Assess(faults, 20)
	if len(f) != 1 || f[0].Text != "USB OVERCURRENT" {
		t.Errorf("only the recent fault counts: %+v", f)
	}
}

func TestViewFor(t *testing.T) {
	pol := DefaultPolicy()
	if v := ViewFor("", Snapshot{}, pol); v.Empty != "NO DATA" {
		t.Errorf("no sample: %+v", v)
	}
	if v := ViewFor("", Snapshot{OK: true}, pol); v.Empty != "NO POWER DATA" {
		t.Errorf("no sources: %+v", v)
	}

	healthy := Snapshot{OK: true, At: t0, HasThrottle: true, LogReadable: true}
	v := ViewFor("", healthy, pol)
	if v.Headline.Text != "POWER OK" || v.Headline.Short != "OK" || v.Headline.Severity != host.SeverityOK {
		t.Errorf("healthy overview headline = %+v", v.Headline)
	}
	if len(v.Rows) != 3 {
		t.Errorf("overview rows = %+v, want volt, throttle and usb", v.Rows)
	}

	bad := Snapshot{OK: true, At: t0, HasThrottle: true, Throttle: 0x50005}
	v = ViewFor(SubRails, bad, pol)
	if v.Headline.Text != "UNDERVOLT NOW" {
		t.Errorf("rails headline = %+v", v.Headline)
	}
	if len(v.Rows) != 4 || v.Rows[0].Text != "Undervolt NOW" || v.Rows[0].Severity != host.SeverityCritical {
		t.Errorf("rails rows = %+v", v.Rows)
	}

	if v = ViewFor(SubEvents, Snapshot{OK: true, HasThrottle: true}, pol); v.Empty != "NO KERNEL LOG" {
		t.Errorf("events without a log: %+v", v)
	}
	if v = ViewFor(SubBattery, healthy, pol); v.Empty != "NO BATTERY" {
		t.Errorf("battery view without a battery: %+v", v)
	}
}

func TestEventsAndUSBViews(t *testing.T) {
	s := Snapshot{OK: true, At: t0, LogReadable: true, Events: []host.PowerEvent{
		{When: t0.Add(-30 * time.Second), Kind: host.EventUSBOverCurrent, Subject: "usb usb1-port2"},
		{When: t0.Add(-3 * time.Minute), Kind: host.EventVoltageNormal},
		{When: t0.Add(-4 * time.Minute), Kind: host.EventUndervoltage},
		{When: t0.Add(-2 * time.Hour), Kind: host.EventUSBOverCurrent, Subject: "usb usb1-port2"},
	}}
	ev := ViewFor(SubEvents, s, DefaultPolicy())
	if ev.Headline.Text != "EVENTS 4" || len(ev.Rows) != 4 {
		t.Fatalf("events view = %+v", ev)
	}
	if ev.Rows[0].Text != "30s OVERCURRENT usb1-port2" || ev.Rows[2].Text != "4m UNDERVOLT" {
		t.Errorf("event rows = %+v", ev.Rows)
	}

	usb := ViewFor(SubUSB, s, DefaultPolicy())
	if usb.Headline.Text != "USB 1 FAULTED" || len(usb.Rows) != 1 {
		t.Fatalf("usb view = %+v", usb)
	}
	if usb.Rows[0].Text != "usb1-port2 x2 30s" || usb.Rows[0].Severity != host.SeverityCritical {
		t.Errorf("usb row = %+v", usb.Rows[0])
	}
}

func TestBatteryViewGraph(t *testing.T) {
	b := Battery{Present: true, Name: "ADS1115", HasVoltage: true, Voltage: 3.9, HasCharge: true, Charge: 63, Derived: true,
		State: StateDischarging, History: []host.Volts{4.0, 3.95, 3.9}}
	v := ViewFor(SubBattery, Snapshot{OK: true, Battery: b}, DefaultPolicy())
	if v.Headline.Text != "3.90V 63%" || v.Headline.Short != "63%" {
		t.Errorf("headline = %+v", v.Headline)
	}
	if len(v.Graph) != 3 || v.Graph[0] != 1 || v.Graph[2] != 0 {
		t.Errorf("graph = %v, want a falling line scaled to [0,1]", v.Graph)
	}
	if v.Graph[1] <= 0 || v.Graph[1] >= 1 {
		t.Errorf("graph middle = %v", v.Graph[1])
	}

	// A steady battery is widened to a minimum span, so it draws a flat
	// line near the middle rather than amplified noise.
	flat := graphOf([]host.Volts{3.90, 3.90, 3.91})
	for _, y := range flat {
		if y < 0.3 || y > 0.7 {
			t.Errorf("steady graph = %v, want values near the middle", flat)
			break
		}
	}
}

func TestAge(t *testing.T) {
	cases := map[time.Duration]string{
		-time.Second: "0s", 12 * time.Second: "12s", 4 * time.Minute: "4m",
		3 * time.Hour: "3h", 72 * time.Hour: "3d",
	}
	for d, want := range cases {
		if got := Age(d); got != want {
			t.Errorf("Age(%v) = %q, want %q", d, got, want)
		}
	}
}
