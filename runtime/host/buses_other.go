//go:build !linux

package host

// SPIDevices returns nil off Linux: there is no sysfs to read.
func SPIDevices() []SPIDevice { return nil }

// I2CDevices returns nil off Linux: there is no sysfs to read.
func I2CDevices() []I2CDevice { return nil }

// I2CClock reports no clock off Linux: there is no device tree to read.
func I2CClock(int) (Frequency, bool) { return 0, false }
