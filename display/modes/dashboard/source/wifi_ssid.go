package source

import "github.com/databeast/cyberhud/runtime/host"

// GetWifiSSID is the connected WiFi network's name, cut to 32 characters, or
// "(no wifi)" when there is none.
func GetWifiSSID() string {
	ssid, ok := host.WifiSSID()
	if !ok {
		return "(no wifi)"
	}
	s := string(ssid)
	if len(s) > 32 {
		s = s[:32]
	}
	return s
}
