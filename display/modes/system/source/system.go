package source

import (
	"image"

	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/runtime/host"
)

// BuildItems returns system information rows for the display panel.
func BuildItems() []string {
	items := []string{
		"Host: " + host.Hostname(),
		"OS: " + host.OSArch(),
		"Uptime: " + Uptime(),
	}
	ips := host.IPv4s()
	if len(ips) == 0 {
		return append(items, "IP: (none)")
	}
	for _, ip := range ips {
		items = append(items, "IP: "+ip)
	}
	return items
}

// Uptime is the system uptime (host.Uptime) formatted, or "n/a" when the host
// cannot report one.
func Uptime() string {
	d := host.Uptime()
	if d <= 0 {
		return "n/a"
	}
	return textfmt.Uptime(d)
}

// BuildSnapshot assembles the model snapshot consumed by system styles.
func BuildSnapshot(getIcon func(name string) (*image.RGBA, bool)) SystemSnapshot {
	return SystemSnapshot{
		Hostname: host.Hostname(),
		OSArch:   host.OSArch(),
		Uptime:   Uptime(),
		IPs:      host.IPv4s(),
		GetIcon:  getIcon,
	}
}
