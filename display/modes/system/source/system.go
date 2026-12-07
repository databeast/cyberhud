package source

import (
	"fmt"
	"image"
	"net"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

)

// BuildItems returns system information rows for the display panel.
func BuildItems() []string {
	hostname := "unknown"
	if h, err := os.Hostname(); err == nil && strings.TrimSpace(h) != "" {
		hostname = h
	}

	items := []string{
		"Host: " + hostname,
		"OS: " + runtime.GOOS + "/" + runtime.GOARCH,
		"Uptime: " + Uptime(),
	}

	ips := IPAddresses()
	if len(ips) == 0 {
		items = append(items, "IP: (none)")
	} else {
		items = append(items, "IP: "+ips[0])
		for _, ip := range ips[1:] {
			items = append(items, "IP: "+ip)
		}
	}
	return items
}

// getHostname returns the system hostname.
func getHostname() string {
	if h, err := os.Hostname(); err == nil && strings.TrimSpace(h) != "" {
		return h
	}
	return "unknown"
}

// IPAddresses returns the IPv4 addresses of all non-loopback UP interfaces.
func IPAddresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	addrs := make([]string, 0, 4)
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		ifAddrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range ifAddrs {
			ip, _, err := net.ParseCIDR(a.String())
			if err != nil || ip == nil {
				continue
			}
			if v4 := ip.To4(); v4 != nil {
				addrs = append(addrs, v4.String())
			}
		}
	}
	return addrs
}

// Uptime reads the system uptime from /proc/uptime on Linux.
// Returns "n/a" on non-Linux systems or read errors.
func Uptime() string {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "n/a"
	}
	fields := strings.Fields(string(b))
	if len(fields) < 1 {
		return "n/a"
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return "n/a"
	}
	return FormatUptime(time.Duration(secs * float64(time.Second)))
}

// FormatUptime formats a duration as a human-readable uptime string.
func FormatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int64(d.Seconds())
	days := total / 86400
	hours := (total % 86400) / 3600
	mins := (total % 3600) / 60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

// BuildSnapshot assembles the model snapshot consumed by system styles.
func BuildSnapshot(getIcon func(name string) (image.Image, bool)) SystemSnapshot {
	return SystemSnapshot{
		Hostname: getHostname(),
		OSArch:   runtime.GOOS + "/" + runtime.GOARCH,
		Uptime:   Uptime(),
		IPs:      IPAddresses(),
		GetIcon:  getIcon,
	}
}
