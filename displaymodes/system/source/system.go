package source

import (
	"image"

	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/runtime/host"
)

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
