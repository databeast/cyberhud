package source

import (
	"os/user"

	wifisource "github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// Host is the set of device facts the auto-generated kinds read. Each is a
// replaceable function so a test can script the device.
type Host struct {
	Hostname func() string
	IP       func() string // primary IPv4 address, empty when none
	SSID     func() string // network the device is associated with, empty when none
	User     func() string // account cyberhud runs as
}

var hostFacts = DeviceHost()

// DeviceHost reads the real device.
func DeviceHost() Host {
	return Host{
		Hostname: host.Hostname,
		IP:       host.PrimaryIP,
		SSID:     func() string { return wifisource.GatherWifiState().SSID },
		User: func() string {
			if u, err := user.Current(); err == nil {
				return u.Username
			}
			return ""
		},
	}
}

// SetHostForTest replaces the device facts and returns a function that
// restores the real ones.
func SetHostForTest(h Host) (restore func()) {
	prev := hostFacts
	hostFacts = h
	return func() { hostFacts = prev }
}
