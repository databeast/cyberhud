package host

import (
	"testing"
	"time"
)

func TestParseKernelRecord(t *testing.T) {
	boot := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rec, ok := parseKernelRecord("4,339,5140900,-;hwmon hwmon1: Undervoltage detected!\n SUBSYSTEM=hwmon\n", boot)
	if !ok {
		t.Fatal("record did not parse")
	}
	if rec.Seq != 339 || rec.Level != 4 {
		t.Errorf("seq/level = %d/%d, want 339/4", rec.Seq, rec.Level)
	}
	if want := boot.Add(5140900 * time.Microsecond); !rec.When.Equal(want) {
		t.Errorf("when = %v, want %v", rec.When, want)
	}
	if rec.Message != "hwmon hwmon1: Undervoltage detected!" {
		t.Errorf("message = %q, continuation lines must be dropped", rec.Message)
	}

	for _, bad := range []string{"", "no separator", "x,1,2,-;m", "1,y,2,-;m", "1,2,z,-;m", "1,2;m"} {
		if _, ok := parseKernelRecord(bad, boot); ok {
			t.Errorf("parseKernelRecord(%q) parsed, want rejected", bad)
		}
	}
}

func TestClassifyPowerEvent(t *testing.T) {
	cases := []struct {
		msg     string
		ok      bool
		kind    PowerEventKind
		subject string
	}{
		{"hwmon hwmon1: Undervoltage detected!", true, EventUndervoltage, ""},
		{"Under-voltage detected! (0x00050005)", true, EventUndervoltage, ""},
		{"hwmon hwmon1: Voltage normalised", true, EventVoltageNormal, ""},
		{"Voltage normalised (0x00000000)", true, EventVoltageNormal, ""},
		{"usb usb1-port2: over-current condition", true, EventUSBOverCurrent, "usb usb1-port2"},
		{"hub 1-0:1.0: over-current change #1", true, EventUSBOverCurrent, "hub 1-0:1.0"},
		{"usb 1-1.2: device descriptor read/64, error -71", true, EventUSBFault, "usb 1-1.2"},
		{"usb 1-1-port2: Cannot enable. Maybe the USB cable is bad?", true, EventUSBFault, "usb 1-1-port2"},
		{"usb 1-1: new high-speed USB device number 3 using xhci_hcd", false, 0, ""},
		{"dwc2: over-current on a port that is not USB core's", false, 0, ""},
		{"NET: Registered protocol family 10", false, 0, ""},
	}
	for _, c := range cases {
		ev, ok := ClassifyPowerEvent(KernelRecord{Message: c.msg})
		if ok != c.ok {
			t.Errorf("%q: ok = %v, want %v", c.msg, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		if ev.Kind != c.kind || ev.Subject != c.subject {
			t.Errorf("%q: kind/subject = %v/%q, want %v/%q", c.msg, ev.Kind, ev.Subject, c.kind, c.subject)
		}
		if ev.Detail != c.msg {
			t.Errorf("%q: detail = %q", c.msg, ev.Detail)
		}
	}
}

func TestThrottleFlags(t *testing.T) {
	th, ok := ParseThrottle("50005\n")
	if !ok || th != 0x50005 {
		t.Fatalf("ParseThrottle = %#x, %v", th, ok)
	}
	if !th.Active(ThrottleUndervoltage) || !th.Active(ThrottleThrottled) {
		t.Error("undervoltage and throttled should be active now")
	}
	if th.Active(ThrottleFreqCapped) || th.Active(ThrottleSoftTempLimit) {
		t.Error("frequency cap and temperature limit should not be active")
	}
	if !th.Occurred(ThrottleUndervoltage) || !th.Occurred(ThrottleThrottled) {
		t.Error("undervoltage and throttle should have occurred since boot")
	}
	if th.Occurred(ThrottleFreqCapped) {
		t.Error("frequency cap should not have occurred")
	}

	if got, ok := ParseThrottle("0x50000"); !ok || got != 0x50000 {
		t.Errorf("0x prefix: %#x, %v", got, ok)
	}
	for _, bad := range []string{"", "  ", "zz", "-1"} {
		if _, ok := ParseThrottle(bad); ok {
			t.Errorf("ParseThrottle(%q) parsed, want rejected", bad)
		}
	}
}

func TestParseSupplyKind(t *testing.T) {
	cases := map[string]SupplyKind{
		"Mains": SupplyMains, "USB": SupplyUSB, "USB_PD": SupplyUSB,
		"Battery": SupplyBattery, "UPS": SupplyUPS, "Wireless": SupplyOther, "": SupplyOther,
	}
	for in, want := range cases {
		if got := parseSupplyKind(in); got != want {
			t.Errorf("parseSupplyKind(%q) = %v, want %v", in, got, want)
		}
	}
}
