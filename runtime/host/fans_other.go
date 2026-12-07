//go:build !linux

package host

// Fans returns nil off Linux: there is no hwmon or thermal sysfs to read.
func Fans() []Fan { return nil }
