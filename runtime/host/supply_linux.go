//go:build linux

package host

import (
	"path/filepath"
	"sort"

	"github.com/prometheus/procfs/sysfs"
)

// microUnits is the kernel's scale for power_supply voltage and current
// attributes: millionths of a volt or ampere.
const microUnits = 1e6

// PowerSupplies lists the kernel's power supplies (/sys/class/power_supply),
// ordered by name. Any user can read them. Returns nil when the host has none,
// which is the normal case for a Raspberry Pi without a UPS or battery HAT.
func PowerSupplies() []PowerSupply { return powerSuppliesAt(sysRoot) }

// powerSuppliesAt is PowerSupplies against a sysfs tree rooted at root.
func powerSuppliesAt(root string) []PowerSupply {
	sfs, err := sysfs.NewFS(root)
	if err != nil {
		return nil
	}
	class, err := sfs.PowerSupplyClass()
	if err != nil || len(class) == 0 {
		return nil
	}
	out := make([]PowerSupply, 0, len(class))
	for name, p := range class {
		s := PowerSupply{Name: name, Kind: parseSupplyKind(p.Type), Status: p.Status}
		if p.Online != nil {
			s.Online, s.HasOnline = *p.Online != 0, true
		}
		if p.Capacity != nil {
			s.Capacity, s.HasCapacity = Percent(max(0, min(100, *p.Capacity))), true
		}
		if p.VoltageNow != nil {
			s.Voltage, s.HasVoltage = Volts(float64(*p.VoltageNow)/microUnits), true
		}
		if p.CurrentNow != nil {
			s.Current, s.HasCurrent = Amps(float64(*p.CurrentNow)/microUnits), true
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ReadThrottle reads the Raspberry Pi firmware's throttle flags. It reports
// false on a host that exposes neither source.
//
// The full bit field comes from the firmware's get_throttled attribute. A
// kernel without it still has the rpi_volt hwmon chip, whose live undervoltage
// alarm fills in the undervoltage bit alone.
func ReadThrottle() (Throttle, bool) { return throttleAt(sysRoot) }

// throttleAt is ReadThrottle against a sysfs tree rooted at root.
func throttleAt(root string) (Throttle, bool) {
	for _, pattern := range []string{
		filepath.Join(root, "devices", "platform", "*", "*firmware", "get_throttled"),
		filepath.Join(root, "devices", "platform", "*firmware", "get_throttled"),
	} {
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			if t, ok := ParseThrottle(readSysString(m)); ok {
				return t, true
			}
		}
	}
	alarms, _ := filepath.Glob(filepath.Join(root, "class", "hwmon", "hwmon*", "in0_lcrit_alarm"))
	for _, a := range alarms {
		if readSysString(filepath.Join(filepath.Dir(a), "name")) != "rpi_volt" {
			continue
		}
		v, ok := readSysInt(a)
		if !ok {
			continue
		}
		var t Throttle
		if v != 0 {
			t = ThrottleUndervoltage
		}
		return t, true
	}
	return 0, false
}
