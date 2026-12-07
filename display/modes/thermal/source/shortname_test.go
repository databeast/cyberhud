package source

import "testing"

func TestShortNames(t *testing.T) {
	cases := []struct {
		labels []string
		want   []string
	}{
		{[]string{"cpu-thermal", "gpu-thermal", "pmic-thermal"}, []string{"CPU", "GPU", "PMIC"}},
		{[]string{"cpu0-thermal", "cpu1-thermal"}, []string{"CPU0", "CPU1"}},
		{[]string{"x86_pkg_temp", "acpitz", "iwlwifi_1", "pch_cannonlake"}, []string{"PKG", "ACPI", "WIFI", "PCH"}},
		{[]string{"soc_thermal", "ddr_thermal", "nvme0"}, []string{"SOC", "DRAM", "NVME"}},
		{[]string{"battery", "thermal_zone12"}, []string{"BATT", "TH12"}},
		{[]string{"cpu-thermal", "cpu-thermal"}, []string{"CPU0", "CPU1"}},
		{[]string{"", "---"}, []string{"ZON0", "ZON1"}},
	}
	for _, c := range cases {
		zones := make([]ZoneReading, len(c.labels))
		for i, l := range c.labels {
			zones[i] = ZoneReading{Label: l}
		}
		got := ShortNames(zones)
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("ShortNames(%q)[%d] = %q, want %q", c.labels, i, got[i], c.want[i])
			}
			if len(got[i]) > shortNameMax {
				t.Errorf("ShortNames(%q)[%d] = %q is longer than %d", c.labels, i, got[i], shortNameMax)
			}
		}
	}
}
