package source

import (
	"image/color"

	"github.com/databeast/cyberhud/internal/version"
	"github.com/databeast/cyberhud/runtime/host"
)

// DashboardContent captures all state needed by dashboard style Build methods.
// The dashboard mode renders a glanceable liveness panel.
type DashboardContent struct {
	Hostname  string // System hostname
	Uptime    string // System uptime duration
	IPAddress string // First non-loopback IPv4 address (or "(no network)")
	WifiSSID  string // Connected SSID ≤32 chars, or "(no wifi)"
	Version   string // Build version ≤64 chars, or "dev"

	// Health is the aggregate liveness verdict (OK / DEGRADED / CRITICAL) plus
	// the contributors dragging it down, if any. It is what distinguishes the
	// dashboard from the dedicated per-subsystem modes: not thermal's zones or
	// system's CPU detail, but a single "is this box okay" roll-up with the
	// culprit named when it is not.
	Health host.Health

	// LEDs is the indicator row: one per health channel measured on this
	// machine, in display order.
	LEDs []LED

	// UI is the note a style appends to the address row saying where the web
	// control UI is, e.g. "(UI: 8080)" or "(UI: local)"; empty when there is
	// no address to attach it to.
	UI string
}

// View is what a dashboard style places: the content and the accent the
// policy resolves to.
type View struct {
	DashboardContent
	Accent color.RGBA
}

// BuildDashboardContent resolves current system state into a DashboardContent.
// Host facts (hostname, uptime, IP) and the health roll-up come from the shared
// runtime/host package, the build version from internal/version, and the wifi
// SSID is dashboard-specific.
func BuildDashboardContent() DashboardContent {
	rawIP := host.PrimaryIP()
	ip := rawIP
	if ip == "" {
		ip = "(no network)"
	}
	webPort, webLAN := host.WebAddr()
	health := host.Report()

	return DashboardContent{
		Hostname:  host.Hostname(),
		Uptime:    GetUptime(),
		IPAddress: ip,
		WifiSSID:  GetWifiSSID(),
		Version:   version.String(),
		Health:    health,
		LEDs:      LEDsFor(health),
		UI:        UILabel(rawIP != "", webPort, webLAN),
	}
}
