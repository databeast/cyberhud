package source

import (
	"fmt"
	"os"

	"github.com/databeast/cyberhud/runtime/host"
)

// GatherWifiState reads the wireless interface's state (host.Wifi) into
// WifiData. With no wireless interface it reports Unavailable, and with one
// that is not associated, Disconnected; it never panics.
func (g *Gatherer) GatherWifiState() WifiData {
	l, err := host.Wifi()
	if err != nil {
		if err != host.ErrNoWifi {
			fmt.Fprintf(os.Stderr, "wifi: %v\n", err)
		}
		return WifiData{ConnectionState: Unavailable, StatusMessage: "WiFi N/A"}
	}
	if !l.Connected {
		return WifiData{InterfaceName: l.Interface, ConnectionState: Disconnected, StatusMessage: "No Network"}
	}

	signalDBm, linkSpeedMbps, signalUnavailable := g.signalInfo(l)
	freqGHz := float64(l.Frequency) / 1000.0
	return WifiData{
		SSID:              truncateSSID(string(l.SSID)),
		SignalStrength:    clampSignal(signalDBm),
		SignalUnavailable: signalUnavailable,
		IPAddress:         host.InterfaceIPv4(l.Interface),
		Frequency:         freqGHz,
		Channel:           frequencyToChannel(freqGHz),
		InterfaceName:     l.Interface,
		LinkSpeed:         linkSpeedMbps,
		ConnectionState:   Connected,
	}
}

// truncateSSID cuts the SSID to 32 bytes, the 802.11 limit. It cuts by byte, so
// a longer multibyte name could end mid-rune.
func truncateSSID(ssid string) string {
	if len(ssid) > 32 {
		return ssid[:32]
	}
	return ssid
}

// clampSignal clamps the signal level to the range -100 to 0.
func clampSignal(dBm int) int {
	return min(max(dBm, -100), 0)
}
