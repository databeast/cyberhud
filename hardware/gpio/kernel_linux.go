//go:build linux

package gpio

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"periph.io/x/conn/v3/gpio"
	"periph.io/x/host/v3/gpioioctl"
)

// The kernel GPIO character device's line info query, from
// include/uapi/linux/gpio.h: GPIO_V2_GET_LINEINFO_IOCTL is
// _IOWR(0xB4, 0x05, struct gpio_v2_line_info), a 256-byte struct.
const gpioV2GetLineInfo = 0xC100B405

const (
	lineFlagUsed          = 1 << 0
	lineFlagBiasPullUp    = 1 << 8
	lineFlagBiasPullDown  = 1 << 9
	lineFlagBiasDisabled  = 1 << 10
	gpioMaxNameSize       = 32
	gpioV2LineNumAttrsMax = 10
)

type gpioV2LineAttribute struct {
	id      uint32
	padding uint32
	value   uint64
}

type gpioV2LineInfo struct {
	name     [gpioMaxNameSize]byte
	consumer [gpioMaxNameSize]byte
	offset   uint32
	numAttrs uint32
	flags    uint64
	attrs    [gpioV2LineNumAttrsMax]gpioV2LineAttribute
	padding  [4]uint32
}

var (
	kernelOnce sync.Once
	kernelHdr  kernelChip
)

// headerKernel is the header's kernel GPIO chip, or nil when the host has
// none (periph found no pinctrl chip, or it cannot be opened).
func headerKernel() kernelChip {
	kernelOnce.Do(func() {
		for _, c := range gpioioctl.Chips {
			label := c.Label()
			if !strings.HasPrefix(label, "pinctrl-bcm") && !strings.HasPrefix(label, "pinctrl-rp1") {
				continue
			}
			// A descriptor of our own for line info: periph keeps its own
			// unexported.
			f, err := os.Open(c.Path())
			if err != nil {
				return
			}
			kernelHdr = &ioctlChip{chip: c, f: f}
			return
		}
	})
	return kernelHdr
}

// ioctlChip is a kernel GPIO chip through periph's gpioioctl, for requests,
// and a descriptor of its own, for line info.
type ioctlChip struct {
	chip *gpioioctl.GPIOChip
	f    *os.File
}

func (c *ioctlChip) line(n int) kernelLine {
	if l := c.chip.ByNumber(n); l != nil {
		return l
	}
	return nil
}

func (c *ioctlChip) info(n int) (lineInfo, bool) {
	var li gpioV2LineInfo
	li.offset = uint32(n)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, c.f.Fd(), gpioV2GetLineInfo, uintptr(unsafe.Pointer(&li))); errno != 0 {
		return lineInfo{}, false
	}
	out := lineInfo{
		used:     li.flags&lineFlagUsed != 0,
		consumer: string(bytes.TrimRight(li.consumer[:], "\x00")),
		pull:     gpio.PullNoChange,
	}
	switch {
	case li.flags&lineFlagBiasPullUp != 0:
		out.pull = gpio.PullUp
	case li.flags&lineFlagBiasPullDown != 0:
		out.pull = gpio.PullDown
	case li.flags&lineFlagBiasDisabled != 0:
		out.pull = gpio.Float
	}
	return out, true
}
