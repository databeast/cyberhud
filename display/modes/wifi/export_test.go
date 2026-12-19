package wifi

import (
	"sync"

	"github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

var WifiRegistryExported = wifiRegistry
var AllowedFGColors = source.FGColors.Allowed
var AllowedSignalDisplay = source.SignalDisplays.Allowed

func RegisteredStyleNames() []string { return wifiRegistry.RegisteredNames() }
func BuildViewForTest(_ interface{}, hints textlayout.TextHints) style.ViewData {
	return BuildViewWithHints(hints)
}

// wifiState is the fixed state the snapshot tests render in place of the
// host's; nil means the real state.
var wifiState struct {
	sync.RWMutex
	data *source.WifiData
}

func init() {
	gatherWifi = func(g *source.Gatherer) source.WifiData {
		wifiState.RLock()
		defer wifiState.RUnlock()
		if wifiState.data != nil {
			return *wifiState.data
		}
		return g.GatherWifiState()
	}
}

// SetTestWifiState makes the mode render data instead of querying the host.
func SetTestWifiState(data source.WifiData) {
	wifiState.Lock()
	defer wifiState.Unlock()
	wifiState.data = &data
}

// ResetTestWifiState restores the mode's host queries.
func ResetTestWifiState() {
	wifiState.Lock()
	defer wifiState.Unlock()
	wifiState.data = nil
}

// MockWifiData returns a deterministic WifiData representing a realistic
// connected WiFi state, for reproducible snapshots.
//
// Fixed values (no randomness):
//
//	SSID: "CyberNet-5G", Signal: -45 dBm (bar level 4),
//	LinkQuality: 78, IP: "192.168.1.42", Frequency: 5.18 GHz (ch 36),
//	LinkSpeed: 867 Mbps, Interface: "wlan0"
func MockWifiData() source.WifiData {
	return source.WifiData{
		SSID:            "CyberNet-5G",
		SignalStrength:  -45,
		LinkQuality:     78,
		IPAddress:       "192.168.1.42",
		Frequency:       5.18,
		Channel:         36,
		InterfaceName:   "wlan0",
		LinkSpeed:       867,
		ConnectionState: source.Connected,
	}
}
