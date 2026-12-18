package source

import (
	"fmt"
	"os"

	"github.com/databeast/cyberhud/runtime/host"
)

// GatherWifiState reads the wireless interface's state with a fresh
// Gatherer.
func GatherWifiState() WifiData {
	return new(Gatherer).GatherWifiState()
}

// GatherWifiState reads the wireless interface's state (host.Wifi) into
// WifiData. With no wireless interface it reports Unavailable, and with one
// that is not associated, Disconnected; it never panics.
func (g *Gatherer) GatherWifiState() WifiData {
	if data, ok := getTestOverride(); ok {
		return data
	}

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
	linkQuality := 0
	if !signalUnavailable {
		linkQuality = signalToQuality(signalDBm)
	}
	return WifiData{
		SSID:              truncateSSID(string(l.SSID)),
		SignalStrength:    clampSignal(signalDBm),
		SignalUnavailable: signalUnavailable,
		LinkQuality:       linkQuality,
		IPAddress:         host.InterfaceIPv4(l.Interface),
		Frequency:         freqGHz,
		Channel:           frequencyToChannel(freqGHz),
		InterfaceName:     l.Interface,
		LinkSpeed:         linkSpeedMbps,
		ConnectionState:   Connected,
	}
}

// signalToQuality converts a dBm value to a link quality percentage (0–100)
// using the same linear mapping as the old /proc/net/wireless approach:
// -110 dBm → 0%, -40 dBm → 100%, linearly interpolated and clamped.
func signalToQuality(dBm int) int {
	if dBm <= -110 {
		return 0
	}
	if dBm >= -40 {
		return 100
	}
	return (dBm + 110) * 100 / 70
}

// truncateSSID ensures the SSID does not exceed 32 characters.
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
