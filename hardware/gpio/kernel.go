package gpio

import "periph.io/x/conn/v3/gpio"

// kernelLine is one header line requested through the kernel's GPIO character
// device: cyberhud configures pins this way, so the kernel knows cyberhud
// holds them and refuses them to anyone else, and releases them when cyberhud
// lets go. Out and In request the line on first use; Close releases it.
type kernelLine interface {
	Out(l gpio.Level) error
	In(pull gpio.Pull, edge gpio.Edge) error
	Read() gpio.Level
	Close()
}

// lineInfo is what the kernel says about a line right now, without anyone
// claiming it: whether it is in use, and by whom (its consumer: a program, or
// a kernel driver such as gpio-leds), and the bias it was given.
type lineInfo struct {
	used     bool
	consumer string
	pull     gpio.Pull
}

// kernelChip is the kernel GPIO chip of the 40-pin header: pinctrl-bcm2835 or
// pinctrl-bcm2711 on a Raspberry Pi 1 to 4, pinctrl-rp1 on a Pi 5. Its line
// numbers are the BCM GPIO numbers.
type kernelChip interface {
	// line is header GPIO n as a line cyberhud can request, nil if the chip
	// has none.
	line(n int) kernelLine
	// info is the kernel's line info of GPIO n, and whether it could be read.
	info(n int) (lineInfo, bool)
}
