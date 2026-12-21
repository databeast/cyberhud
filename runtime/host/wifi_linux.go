//go:build linux

package host

import (
	"errors"
	"fmt"

	nlwifi "github.com/mdlayher/wifi"
)

// Wifi reads the first wireless station interface over NL80211 (netlink).
// It returns ErrNoWifi, wrapped with the cause, when there is no NL80211 or
// no station interface.
func Wifi() (WifiLink, error) {
	c, err := nlwifi.New()
	if err != nil {
		return WifiLink{}, fmt.Errorf("%w: open NL80211: %v", ErrNoWifi, err)
	}
	defer c.Close()

	interfaces, err := c.Interfaces()
	if err != nil {
		return WifiLink{}, fmt.Errorf("%w: enumerate interfaces: %v", ErrNoWifi, err)
	}
	var ifi *nlwifi.Interface
	for _, iface := range interfaces {
		if iface.Type == nlwifi.InterfaceTypeStation {
			ifi = iface
			break
		}
	}
	if ifi == nil {
		return WifiLink{}, ErrNoWifi
	}

	l := WifiLink{Interface: ifi.Name}
	bss, err := c.BSS(ifi)
	if err != nil || bss == nil {
		return l, nil // not associated
	}
	l.Connected = true
	l.SSID = SSID(bss.SSID)
	l.BSSID = bss.BSSID
	l.Frequency = MHz(bss.Frequency)
	// The library reports a missing signal as zero, indistinguishable from
	// 0 dBm, and in hundredths of a dBm; only negative values are real.
	if bss.Signal < 0 {
		l.BSSSignal = DBm(bss.Signal / 100)
	}

	stations, err := c.StationInfo(ifi)
	switch {
	case err != nil:
		l.StationErr = err
	case len(stations) == 0 || stations[0] == nil:
		l.StationErr = errors.New("no station info")
	default:
		l.Station = &WifiStation{Signal: DBm(stations[0].Signal), TxBitrate: stations[0].TransmitBitrate}
	}
	return l, nil
}
