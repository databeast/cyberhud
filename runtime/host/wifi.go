package host

import (
	"errors"
	"net"
)

// InterfaceIPv4 is the first IPv4 address of the named interface, or "" when
// it has none or does not exist.
func InterfaceIPv4(name string) string {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		ip, _, err := net.ParseCIDR(a.String())
		if err != nil || ip == nil {
			continue
		}
		if v4 := ip.To4(); v4 != nil {
			return v4.String()
		}
	}
	return ""
}

// SSID is a wireless network's name.
type SSID string

// DBm is a signal level in decibel-milliwatts; 0 is "not reported".
type DBm int

// MHz is a radio frequency in megahertz.
type MHz int

// ErrNoWifi is Wifi's error when the host has no wireless station interface,
// or no way to ask about one.
var ErrNoWifi = errors.New("host: no wifi interface")

// WifiLink is the state of the host's wireless station interface.
type WifiLink struct {
	// Interface is the station interface's name.
	Interface string
	// Connected is whether the interface is associated with a network; the
	// fields below are set only when it is.
	Connected bool
	SSID      SSID
	BSSID     net.HardwareAddr
	Frequency MHz
	// BSSSignal is the network's signal as the last scan saw it, or 0 when
	// the driver reported none.
	BSSSignal DBm
	// Station is the associated station's own signal and transmit rate, nil
	// when the driver would not report it (StationErr says why).
	Station    *WifiStation
	StationErr error
}

// WifiStation is the associated station's signal and transmit rate.
type WifiStation struct {
	Signal DBm
	// TxBitrate is the transmit bit rate in bits per second.
	TxBitrate int
}

// WifiSSID is the name of the network the host's wireless interface is
// connected to, and whether it is connected to one.
func WifiSSID() (SSID, bool) {
	l, err := Wifi()
	if err != nil || !l.Connected || l.SSID == "" {
		return "", false
	}
	return l.SSID, true
}
