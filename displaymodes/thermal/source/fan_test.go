package source

import (
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

func TestFanStopped(t *testing.T) {
	cases := []struct {
		name string
		fan  host.Fan
		want bool
	}{
		{"rpm zero", host.Fan{HasRPM: true}, true},
		{"rpm turning", host.Fan{HasRPM: true, RPM: 900}, false},
		{"rpm wins over duty", host.Fan{HasRPM: true, RPM: 900, HasDuty: true}, false},
		{"duty zero", host.Fan{HasDuty: true}, true},
		{"level zero", host.Fan{HasLevel: true, Level: host.CoolingLevel{Max: 4}}, true},
		{"level up", host.Fan{HasLevel: true, Level: host.CoolingLevel{Cur: 1, Max: 4}}, false},
		{"no readings", host.Fan{}, false},
	}
	for _, c := range cases {
		if got := FanStopped(c.fan); got != c.want {
			t.Errorf("%s: FanStopped = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestFanPercent(t *testing.T) {
	cases := []struct {
		name   string
		fan    host.Fan
		want   int
		wantOK bool
	}{
		{"duty", host.Fan{HasDuty: true, Duty: 0.482}, 48, true},
		{"duty over full", host.Fan{HasDuty: true, Duty: 1.4}, 100, true},
		{"level", host.Fan{HasLevel: true, Level: host.CoolingLevel{Cur: 1, Max: 4}}, 25, true},
		{"duty wins over level", host.Fan{HasDuty: true, Duty: 0.5, HasLevel: true, Level: host.CoolingLevel{Cur: 4, Max: 4}}, 50, true},
		{"level without max", host.Fan{HasLevel: true, Level: host.CoolingLevel{Cur: 1}}, 0, false},
		{"rpm only", host.Fan{HasRPM: true, RPM: 2000}, 0, false},
	}
	for _, c := range cases {
		got, ok := FanPercent(c.fan)
		if got != c.want || ok != c.wantOK {
			t.Errorf("%s: FanPercent = %d, %v; want %d, %v", c.name, got, ok, c.want, c.wantOK)
		}
	}
}

func TestFanSpin(t *testing.T) {
	if got := FanSpin(host.Fan{HasRPM: true}); got != 0 {
		t.Errorf("stopped fan spins at %v, want 0", got)
	}
	slow := FanSpin(host.Fan{HasRPM: true, RPM: 500})
	fast := FanSpin(host.Fan{HasRPM: true, RPM: 4500})
	if !(minSpinTurns <= slow && slow < fast && fast <= maxSpinTurns) {
		t.Errorf("spin slow=%v fast=%v, want %v <= slow < fast <= %v", slow, fast, minSpinTurns, maxSpinTurns)
	}
	if got := FanSpin(host.Fan{HasRPM: true, RPM: 99999}); got != maxSpinTurns {
		t.Errorf("a fan over full speed spins at %v, want %v", got, maxSpinTurns)
	}
	byDuty := FanSpin(host.Fan{HasRPM: true, RPM: 100, HasDuty: true, Duty: 1})
	if byDuty != maxSpinTurns {
		t.Errorf("duty drives the spin before RPM: got %v, want %v", byDuty, maxSpinTurns)
	}
}

func TestFanNames(t *testing.T) {
	if got := FanNames(1); len(got) != 1 || got[0] != "FAN" {
		t.Errorf("FanNames(1) = %q, want [FAN]", got)
	}
	got := FanNames(3)
	for i, want := range []string{"FAN0", "FAN1", "FAN2"} {
		if got[i] != want {
			t.Errorf("FanNames(3)[%d] = %q, want %q", i, got[i], want)
		}
	}
	if len(FanNames(0)) != 0 {
		t.Error("FanNames(0) is not empty")
	}
}
