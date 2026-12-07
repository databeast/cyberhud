//go:build linux

package host

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// sysTree builds a fake sysfs under a temp dir.
type sysTree struct {
	t    *testing.T
	root string
}

func newSysTree(t *testing.T) sysTree { return sysTree{t: t, root: t.TempDir()} }

func (s sysTree) file(rel, content string) {
	s.t.Helper()
	p := filepath.Join(s.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content+"\n"), 0o644); err != nil {
		s.t.Fatal(err)
	}
}

func (s sysTree) link(rel, target string) {
	s.t.Helper()
	p := filepath.Join(s.root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		s.t.Fatal(err)
	}
	if err := os.Symlink(target, p); err != nil {
		s.t.Fatal(err)
	}
}

func (s sysTree) dir(rel string) {
	s.t.Helper()
	if err := os.MkdirAll(filepath.Join(s.root, rel), 0o755); err != nil {
		s.t.Fatal(err)
	}
}

func TestFansMergesHwmonAndCoolingDeviceOfOneFan(t *testing.T) {
	s := newSysTree(t)
	// One physical fan on a platform device, seen as both hwmon and a cooling device.
	s.dir("devices/platform/cooling_fan")
	s.file("class/hwmon/hwmon2/name", "pwmfan")
	s.file("class/hwmon/hwmon2/fan1_input", "2950")
	s.file("class/hwmon/hwmon2/pwm1", "102")
	s.link("class/hwmon/hwmon2/device", "../../../devices/platform/cooling_fan")

	s.file("class/thermal/cooling_device0/type", "pwm-fan")
	s.file("class/thermal/cooling_device0/cur_state", "2")
	s.file("class/thermal/cooling_device0/max_state", "4")
	s.link("class/thermal/cooling_device0/device", "../../../devices/platform/cooling_fan")

	// A throttling device that is not a fan.
	s.file("class/thermal/cooling_device1/type", "thermal-cpufreq-0")
	s.file("class/thermal/cooling_device1/cur_state", "0")
	s.file("class/thermal/cooling_device1/max_state", "9")

	// Zone 0 drives the fan through two trips (two links to the same device).
	s.dir("class/thermal/thermal_zone0")
	s.link("class/thermal/thermal_zone0/cdev0", "../cooling_device0")
	s.link("class/thermal/thermal_zone0/cdev1", "../cooling_device0")
	s.file("class/thermal/thermal_zone0/cdev0_trip_point", "1")
	s.link("class/thermal/thermal_zone0/cdev2", "../cooling_device1")

	got := fansAt(s.root)
	want := []Fan{{
		Name:     "pwmfan fan1",
		Source:   FanHwmon,
		RPM:      2950,
		HasRPM:   true,
		Duty:     DutyCycle(102.0 / 255.0),
		HasDuty:  true,
		Level:    CoolingLevel{Cur: 2, Max: 4},
		HasLevel: true,
		Zones:    []int{0},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fansAt =\n %+v\nwant\n %+v", got, want)
	}
}

func TestFansReportsSeparateSources(t *testing.T) {
	s := newSysTree(t)
	// A motherboard chip with two fans, one labelled, no PWM.
	s.file("class/hwmon/hwmon0/name", "nct6775")
	s.file("class/hwmon/hwmon0/fan1_input", "1200")
	s.file("class/hwmon/hwmon0/fan1_label", "CPU Fan")
	s.file("class/hwmon/hwmon0/fan2_input", "0")
	// A cooling-device fan with no hwmon twin, driven by zones 3 and 1.
	s.file("class/thermal/cooling_device4/type", "Fan")
	s.file("class/thermal/cooling_device4/cur_state", "1")
	s.file("class/thermal/cooling_device4/max_state", "3")
	s.dir("class/thermal/thermal_zone1")
	s.dir("class/thermal/thermal_zone3")
	s.link("class/thermal/thermal_zone3/cdev0", "../cooling_device4")
	s.link("class/thermal/thermal_zone1/cdev0", "../cooling_device4")

	got := fansAt(s.root)
	want := []Fan{
		{Name: "CPU Fan", Source: FanHwmon, RPM: 1200, HasRPM: true},
		{Name: "nct6775 fan2", Source: FanHwmon, RPM: 0, HasRPM: true},
		{Name: "Fan", Source: FanCoolingDevice, Level: CoolingLevel{Cur: 1, Max: 3}, HasLevel: true, Zones: []int{1, 3}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("fansAt =\n %+v\nwant\n %+v", got, want)
	}
}

func TestFansNoneIsNil(t *testing.T) {
	if got := fansAt(newSysTree(t).root); got != nil {
		t.Fatalf("empty sysfs: fansAt = %+v, want nil", got)
	}
}

func TestCoolingLevelFraction(t *testing.T) {
	cases := []struct {
		l    CoolingLevel
		want float64
	}{
		{CoolingLevel{0, 4}, 0},
		{CoolingLevel{2, 4}, 0.5},
		{CoolingLevel{4, 4}, 1},
		{CoolingLevel{5, 4}, 1},
		{CoolingLevel{1, 0}, 0},
	}
	for _, c := range cases {
		if got := c.l.Fraction(); got != c.want {
			t.Errorf("%+v.Fraction() = %v, want %v", c.l, got, c.want)
		}
	}
}
