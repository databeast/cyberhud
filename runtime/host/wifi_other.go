//go:build !linux

package host

// Wifi returns ErrNoWifi off Linux (no NL80211).
func Wifi() (WifiLink, error) { return WifiLink{}, ErrNoWifi }
