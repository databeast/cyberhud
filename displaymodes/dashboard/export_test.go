package dashboard

import (
	"sync"

	"github.com/databeast/cyberhud/displaymodes/dashboard/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// ResetPolicy resets the dashboard policy to defaults.
func ResetPolicy() { policy.Set(source.DefaultPolicy()) }

// content is the fixed content the snapshot tests render in place of the
// host's; nil means the real content.
var content struct {
	sync.RWMutex
	data *source.DashboardContent
}

func init() {
	buildContent = func() source.DashboardContent {
		content.RLock()
		defer content.RUnlock()
		if content.data != nil {
			return *content.data
		}
		return source.BuildDashboardContent()
	}
}

// SetTestDashboardContent makes BuildView render data instead of querying the host.
func SetTestDashboardContent(data source.DashboardContent) {
	content.Lock()
	defer content.Unlock()
	content.data = &data
}

// ResetTestDashboardContent restores BuildView's host queries.
func ResetTestDashboardContent() {
	content.Lock()
	defer content.Unlock()
	content.data = nil
}

// MockDashboardContent returns a deterministic DashboardContent representing a
// realistic liveness panel state. Snapshot tests use it for reproducible
// output that does not depend on the hostname, IP, uptime, or WiFi state of
// the machine running the test (e.g. a GitHub Actions runner).
//
// The Health verdict is deliberately WARN (not OK) so snapshots exercise the
// health row and its severity colorization; an all-OK fixture would never
// render anything but green and would hide a broken warn/crit path.
func MockDashboardContent() source.DashboardContent {
	return WithHealth(source.DashboardContent{
		Hostname:  "cyberdeck-01",
		Uptime:    "5d 12h",
		IPAddress: "192.168.1.42",
		WifiSSID:  "CyberNet-5G",
		Version:   "v1.0.0",
		UI:        source.UILabel(true, 8080, true),
	}, host.Health{
		Overall:  host.SeverityWarn,
		Degraded: []host.Contributor{{Name: host.ChannelTemp, Detail: "78°C", Severity: host.SeverityWarn}},
	})
}

// WithHealth returns c carrying health h, as measured on a machine that checks
// every channel, with the LED row derived from it.
func WithHealth(c source.DashboardContent, h host.Health) source.DashboardContent {
	h.Checked = []host.Channel{host.ChannelPwr, host.ChannelCPU, host.ChannelMem, host.ChannelNet, host.ChannelTemp}
	c.Health = h
	c.LEDs = source.LEDsFor(h)
	return c
}
