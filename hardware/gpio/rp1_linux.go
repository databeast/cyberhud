//go:build linux

package gpio

import (
	"bytes"
	"log"
	"os"
	"sync"
	"syscall"
)

var (
	rp1Once sync.Once
	rp1Map  *rp1Bank
)

// rp1 is the RP1's GPIO registers, mapped read-only, or nil on a host without
// an RP1 (anything but a Raspberry Pi 5) or where the map cannot be opened.
// It finds the RP1 the way pinctrl does: the device tree's gpio0 alias names
// the GPIO block, whose compatible says what it is, and /dev/gpiomem0 maps
// it.
func rp1() *rp1Bank {
	rp1Once.Do(func() {
		const dt = "/sys/firmware/devicetree/base"
		alias, err := os.ReadFile(dt + "/aliases/gpio0")
		if err != nil {
			return
		}
		compatible, err := os.ReadFile(dt + string(bytes.TrimRight(alias, "\x00")) + "/compatible")
		if err != nil || !bytes.Contains(compatible, []byte("raspberrypi,rp1-gpio")) {
			return
		}
		f, err := os.Open("/dev/gpiomem0")
		if err != nil {
			log.Printf("gpio: RP1 found but /dev/gpiomem0 cannot be opened, so pins cyberhud did not configure are not shown: %v", err)
			return
		}
		defer f.Close() // the mapping outlives the descriptor
		mem, err := syscall.Mmap(int(f.Fd()), 0, rp1MapSize, syscall.PROT_READ, syscall.MAP_SHARED)
		if err != nil {
			log.Printf("gpio: RP1 found but /dev/gpiomem0 cannot be mapped, so pins cyberhud did not configure are not shown: %v", err)
			return
		}
		rp1Map = &rp1Bank{mem: mem}
	})
	return rp1Map
}
