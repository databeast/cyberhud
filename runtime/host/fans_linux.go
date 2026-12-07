//go:build linux

package host

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/prometheus/procfs/sysfs"
)

// sysRoot is where sysfs is mounted.
const sysRoot = "/sys"

// pwmMax is the full-scale value of an hwmon pwmN attribute.
const pwmMax = 255

var (
	hwmonFanInput = regexp.MustCompile(`^fan(\d+)_input$`)
	zoneDirID     = regexp.MustCompile(`^thermal_zone(\d+)$`)
)

// Fans returns every fan the kernel exposes, from hwmon (RPM, PWM duty) and
// from fan-type thermal cooling devices (level, driving zones). A fan seen
// through both is merged into one entry. Any user can read these; no
// privilege is needed. Returns nil when the host has no fans.
func Fans() []Fan { return fansAt(sysRoot) }

// fansAt is Fans against a sysfs tree rooted at root, so tests can supply
// their own.
func fansAt(root string) []Fan {
	out := hwmonFans(root)

	for _, c := range coolingFans(root) {
		merged := false
		if c.device != "" {
			for i := range out {
				if out[i].fan.Source == FanHwmon && out[i].device == c.device && !out[i].fan.HasLevel {
					out[i].fan.Level, out[i].fan.HasLevel = c.fan.Level, true
					out[i].fan.Zones = c.fan.Zones
					merged = true
					break
				}
			}
		}
		if !merged {
			out = append(out, c)
		}
	}

	fans := make([]Fan, len(out))
	for i, l := range out {
		fans[i] = l.fan
	}
	sort.SliceStable(fans, func(i, j int) bool {
		if fans[i].Source != fans[j].Source {
			return fans[i].Source < fans[j].Source
		}
		return fans[i].Name < fans[j].Name
	})
	if len(fans) == 0 {
		return nil
	}
	return fans
}

// locatedFan is a fan plus the resolved path of its platform device ("" when
// unknown), which is how the two kernel views of one fan are matched.
type locatedFan struct {
	fan    Fan
	device string
}

// hwmonFans reads every fanN_input under /sys/class/hwmon.
func hwmonFans(root string) []locatedFan {
	chips, _ := filepath.Glob(filepath.Join(root, "class", "hwmon", "hwmon*"))
	var out []locatedFan
	for _, chip := range chips {
		entries, err := os.ReadDir(chip)
		if err != nil {
			continue
		}
		chipName := readSysString(filepath.Join(chip, "name"))
		device := resolveDevice(chip)
		for _, e := range entries {
			m := hwmonFanInput.FindStringSubmatch(e.Name())
			if m == nil {
				continue
			}
			rpm, ok := readSysInt(filepath.Join(chip, e.Name()))
			if !ok {
				continue
			}
			f := Fan{Source: FanHwmon, RPM: RPM(rpm), HasRPM: true}
			f.Name = readSysString(filepath.Join(chip, "fan"+m[1]+"_label"))
			if f.Name == "" {
				f.Name = strings.TrimSpace(fmt.Sprintf("%s fan%s", chipName, m[1]))
			}
			if pwm, ok := readSysInt(filepath.Join(chip, "pwm"+m[1])); ok {
				f.Duty, f.HasDuty = DutyCycle(clampFraction(float64(pwm)/pwmMax)), true
			}
			out = append(out, locatedFan{fan: f, device: device})
		}
	}
	return out
}

// coolingFans reads the fan-type thermal cooling devices and the zones bound
// to each.
func coolingFans(root string) []locatedFan {
	sfs, err := sysfs.NewFS(root)
	if err != nil {
		return nil
	}
	stats, err := sfs.ClassCoolingDeviceStats()
	if err != nil {
		return nil
	}
	zones := coolingZones(root)
	var out []locatedFan
	for _, s := range stats {
		if !strings.Contains(strings.ToLower(s.Type), "fan") {
			continue // processor/cpufreq throttling, powerclamp, ...: not fans
		}
		dir := filepath.Join(root, "class", "thermal", "cooling_device"+s.Name)
		f := Fan{
			Name:     s.Type,
			Source:   FanCoolingDevice,
			Level:    CoolingLevel{Cur: int(max(s.CurState, 0)), Max: int(max(s.MaxState, 0))},
			HasLevel: true,
			Zones:    zones[s.Name],
		}
		out = append(out, locatedFan{fan: f, device: resolveDevice(dir)})
	}
	return out
}

// coolingZones maps each cooling device number to the ascending IDs of the
// thermal zones whose cdevN links point at it.
func coolingZones(root string) map[string][]int {
	links, _ := filepath.Glob(filepath.Join(root, "class", "thermal", "thermal_zone*", "cdev[0-9]*"))
	out := map[string][]int{}
	for _, link := range links {
		if strings.Contains(filepath.Base(link), "_") {
			continue // cdevN_trip_point, cdevN_weight: attributes, not links
		}
		m := zoneDirID.FindStringSubmatch(filepath.Base(filepath.Dir(link)))
		if m == nil {
			continue
		}
		target, err := os.Readlink(link)
		if err != nil {
			continue
		}
		dev := strings.TrimPrefix(filepath.Base(target), "cooling_device")
		id, _ := strconv.Atoi(m[1])
		out[dev] = append(out[dev], id)
	}
	for dev := range out {
		sort.Ints(out[dev])
		out[dev] = dedupInts(out[dev])
	}
	return out
}

// resolveDevice returns the absolute path a sysfs entry's "device" link
// points at, or "" when it has none.
func resolveDevice(dir string) string {
	p, err := filepath.EvalSymlinks(filepath.Join(dir, "device"))
	if err != nil {
		return ""
	}
	return p
}

func readSysString(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readSysInt(path string) (int64, bool) {
	s := readSysString(path)
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func clampFraction(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func dedupInts(s []int) []int {
	out := s[:0]
	for i, v := range s {
		if i == 0 || v != s[i-1] {
			out = append(out, v)
		}
	}
	return out
}
