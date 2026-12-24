package gpio

import (
	"periph.io/x/conn/v3/gpio"
	"periph.io/x/host/v3/bcm283x"
)

// pinReader reads what a pin is doing straight from the SoC's registers,
// without touching its configuration. It is the only way the manager looks at
// a pin it did not configure itself: a kernel GPIO line (periph's gpioioctl,
// as on a Raspberry Pi 5) turns itself into an input when its function or
// level is read through periph, which would hijack whatever drives it.
type pinReader interface {
	// read returns the pin's level, its function in periph's spelling ("In",
	// "Out", "SPI0_MOSI", "I2C1_SDA"…, "" for none), and whether the function
	// was selected on purpose, which makes an input pin in use even while it
	// holds still. A SoC whose pins are all inputs at power-up cannot tell,
	// and reports false.
	read() (level gpio.Level, fn string, selected bool)
}

// readerFor is the register reader of the pin p (BCM GPIO number num), or nil
// when the host has none for it.
func readerFor(p gpio.PinIO, num int) pinReader {
	if b, ok := p.(*bcm283x.Pin); ok {
		return bcmReader{b}
	}
	if bank := rp1(); bank != nil {
		return rp1Reader{bank: bank, num: num}
	}
	return nil
}

// bcmReader reads a pin of the BCM283x and BCM2711 (Raspberry Pi 1 to 4)
// through periph, whose register reads leave the pin alone.
type bcmReader struct{ p *bcm283x.Pin }

func (r bcmReader) read() (gpio.Level, string, bool) {
	return r.p.FastRead(), string(r.p.Func()), false
}
