//go:build !linux

package host

// PowerSupplies returns nil off Linux: there is no power_supply class to read.
func PowerSupplies() []PowerSupply { return nil }

// ReadThrottle reports false off Linux: there is no Raspberry Pi firmware to ask.
func ReadThrottle() (Throttle, bool) { return 0, false }
