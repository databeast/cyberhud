package styles

import (
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func TestFanText(t *testing.T) {
	cases := []struct {
		name string
		fan  host.Fan
		want string
	}{
		{"rpm and duty", host.Fan{HasRPM: true, RPM: 2310, HasDuty: true, Duty: 0.48}, "FAN0 2310rpm 48%"},
		{"rpm only", host.Fan{HasRPM: true, RPM: 900}, "FAN0 900rpm"},
		{"level only", host.Fan{HasLevel: true, Level: host.CoolingLevel{Cur: 2, Max: 4}}, "FAN0 50%"},
		{"stopped", host.Fan{HasRPM: true}, "FAN0 STOP"},
		{"no readings", host.Fan{}, "FAN0 --"},
	}
	for _, c := range cases {
		if got := fanText("FAN0", c.fan); got != c.want {
			t.Errorf("%s: fanText = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestHottestPairedZone(t *testing.T) {
	zones := []source.ZoneReading{
		{ZoneID: 0, TempC: 50},
		{ZoneID: 1, TempC: 70},
		{ZoneID: 2, TempC: 90},
	}
	z, ok := hottestPairedZone(zones, host.Fan{Zones: []int{0, 1}})
	if !ok || z.ZoneID != 1 {
		t.Errorf("hottest of zones 0 and 1 = %+v, %v; want zone 1", z, ok)
	}
	if _, ok := hottestPairedZone(zones, host.Fan{}); ok {
		t.Error("a fan with no zones is paired")
	}
	if _, ok := hottestPairedZone(zones, host.Fan{Zones: []int{7}}); ok {
		t.Error("a fan whose zone is not in the snapshot is paired")
	}
}

func TestDimmedKeepsAlphaAndScalesChannels(t *testing.T) {
	got := dimmed(color.RGBA{R: 200, G: 100, B: 0, A: 255})
	want := color.RGBA{R: 60, G: 30, B: 0, A: 255}
	if got != want {
		t.Errorf("dimmed = %+v, want %+v", got, want)
	}
}
