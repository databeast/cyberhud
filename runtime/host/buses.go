package host

// SPIDevice is one chip select of an SPI bus the kernel has a device for:
// spi<Bus>.<ChipSelect>, and the driver bound to it ("spidev" for a device
// user programs open through /dev/spidev<Bus>.<ChipSelect>, a kernel driver's
// name otherwise, "" for none).
type SPIDevice struct {
	Bus, ChipSelect int
	Driver          string
}

// I2CDevice is one device the kernel knows on an I2C bus: declared by the
// device tree or a user, with its name and the driver bound to it ("" for
// none). Devices that user programs reach through /dev/i2c-N are not listed:
// the kernel does not know them.
type I2CDevice struct {
	Bus    int
	Addr   uint16
	Name   string
	Driver string
}

// Frequency is a clock rate in hertz.
type Frequency uint32
