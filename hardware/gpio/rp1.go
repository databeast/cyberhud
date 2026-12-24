package gpio

import (
	"fmt"
	"strings"
	"sync/atomic"
	"unsafe"

	"periph.io/x/conn/v3/gpio"
)

// The RP1 (Raspberry Pi 5) GPIO block's register map, as Raspberry Pi's
// pinctrl tool reads it (utils/pinctrl/gpiochip_rp1.c). The 40-pin header is
// GPIO 0-27, all in bank 0.
const (
	rp1MapSize = 0x30000

	rp1IOBank0   = 0x00000 // per pin: status word, then control word
	rp1SysRIO0   = 0x10000 // registered I/O: output, output enable, synced input
	rp1PadsBank0 = 0x20000 // per pin pad control, after a voltage-select word

	rp1RIOOE     = 0x4
	rp1RIOSyncIn = 0x8

	rp1FselMask   = 0x1f
	rp1FselSysRIO = 5    // plain GPIO
	rp1FselNull   = 0x1f // no function: the pin is unused
	rp1PadIE      = 1 << 6

	rp1BankPins = 28
)

// rp1Bank is the RP1's bank 0 registers, mapped read-only.
type rp1Bank struct{ mem []byte }

// word is the 32-bit register at off, loaded atomically so every read goes to
// the hardware.
func (b *rp1Bank) word(off int) uint32 {
	return atomic.LoadUint32((*uint32)(unsafe.Pointer(&b.mem[off])))
}

// rp1Reader reads one header pin of the RP1.
type rp1Reader struct {
	bank *rp1Bank
	num  int
}

func (r rp1Reader) read() (gpio.Level, string, bool) {
	n := r.num
	if n < 0 || n >= rp1BankPins {
		return gpio.Low, "", false
	}
	bit := uint32(1) << n
	level := gpio.Low
	if r.bank.word(rp1PadsBank0+4+n*4)&rp1PadIE != 0 && r.bank.word(rp1SysRIO0+rp1RIOSyncIn)&bit != 0 {
		level = gpio.High
	}
	switch fsel := r.bank.word(rp1IOBank0+(n*2+1)*4) & rp1FselMask; {
	case fsel == rp1FselNull:
		return level, "", false
	case fsel == rp1FselSysRIO:
		if r.bank.word(rp1SysRIO0+rp1RIOOE)&bit != 0 {
			return level, "Out", true
		}
		return level, "In", true
	case int(fsel) < len(rp1Funcs[n]):
		return level, rp1FuncName(rp1Funcs[n][fsel]), true
	default:
		return level, fmt.Sprintf("ALT%d", fsel), true
	}
}

// rp1FuncName is an RP1 function name in the spelling periph uses for the
// BCM283x, which the bus grouping reads: "SDA1" is "I2C1_SDA", "TXD0" is
// "UART0_TX", "GPCLK0" is "GPCLK0_CLK". Names already in that form pass
// through.
func rp1FuncName(name string) string {
	for _, m := range []struct{ prefix, bus, role string }{
		{"SDA", "I2C", "SDA"}, {"SCL", "I2C", "SCL"},
		{"TXD", "UART", "TX"}, {"RXD", "UART", "RX"},
		{"CTS", "UART", "CTS"}, {"RTS", "UART", "RTS"},
		{"GPCLK", "GPCLK", "CLK"},
	} {
		if idx, ok := strings.CutPrefix(name, m.prefix); ok && idx != "" && !strings.Contains(idx, "_") {
			if m.bus == "GPCLK" {
				return name + "_" + m.role
			}
			return m.bus + idx + "_" + m.role
		}
	}
	if idx, ok := strings.CutPrefix(name, "PIO"); ok && !strings.Contains(idx, "_") {
		return "PIO_" + idx
	}
	return name
}

// rp1Funcs is each header GPIO's alternate functions by function select,
// from pinctrl's table; "" is none. Select 5 is plain GPIO and 6 the RP1's
// own processors' GPIO, which no view can say anything about.
var rp1Funcs = [rp1BankPins][9]string{
	{"SPI0_SIO3", "DPI_PCLK", "TXD1", "SDA0", "", "", "PROC_RIO", "PIO0", "SPI2_CE0"},
	{"SPI0_SIO2", "DPI_DE", "RXD1", "SCL0", "", "", "PROC_RIO", "PIO1", "SPI2_SIO1"},
	{"SPI0_CE3", "DPI_VSYNC", "CTS1", "SDA1", "IR_RX0", "", "PROC_RIO", "PIO2", "SPI2_SIO0"},
	{"SPI0_CE2", "DPI_HSYNC", "RTS1", "SCL1", "IR_TX0", "", "PROC_RIO", "PIO3", "SPI2_SCLK"},
	{"GPCLK0", "DPI_D0", "TXD2", "SDA2", "RI0", "", "PROC_RIO", "PIO4", "SPI3_CE0"},
	{"GPCLK1", "DPI_D1", "RXD2", "SCL2", "DTR0", "", "PROC_RIO", "PIO5", "SPI3_SIO1"},
	{"GPCLK2", "DPI_D2", "CTS2", "SDA3", "DCD0", "", "PROC_RIO", "PIO6", "SPI3_SIO0"},
	{"SPI0_CE1", "DPI_D3", "RTS2", "SCL3", "DSR0", "", "PROC_RIO", "PIO7", "SPI3_SCLK"},
	{"SPI0_CE0", "DPI_D4", "TXD3", "SDA0", "", "", "PROC_RIO", "PIO8", "SPI4_CE0"},
	{"SPI0_MISO", "DPI_D5", "RXD3", "SCL0", "", "", "PROC_RIO", "PIO9", "SPI4_SIO0"},
	{"SPI0_MOSI", "DPI_D6", "CTS3", "SDA1", "", "", "PROC_RIO", "PIO10", "SPI4_SIO1"},
	{"SPI0_SCLK", "DPI_D7", "RTS3", "SCL1", "", "", "PROC_RIO", "PIO11", "SPI4_SCLK"},
	{"PWM0_CHAN0", "DPI_D8", "TXD4", "SDA2", "AAUD_LEFT", "", "PROC_RIO", "PIO12", "SPI5_CE0"},
	{"PWM0_CHAN1", "DPI_D9", "RXD4", "SCL2", "AAUD_RIGHT", "", "PROC_RIO", "PIO13", "SPI5_SIO1"},
	{"PWM0_CHAN2", "DPI_D10", "CTS4", "SDA3", "TXD0", "", "PROC_RIO", "PIO14", "SPI5_SIO0"},
	{"PWM0_CHAN3", "DPI_D11", "RTS4", "SCL3", "RXD0", "", "PROC_RIO", "PIO15", "SPI5_SCLK"},
	{"SPI1_CE2", "DPI_D12", "DSI0_TE_EXT", "", "CTS0", "", "PROC_RIO", "PIO16", ""},
	{"SPI1_CE1", "DPI_D13", "DSI1_TE_EXT", "", "RTS0", "", "PROC_RIO", "PIO17", ""},
	{"SPI1_CE0", "DPI_D14", "I2S0_SCLK", "PWM0_CHAN2", "I2S1_SCLK", "", "PROC_RIO", "PIO18", "GPCLK1"},
	{"SPI1_MISO", "DPI_D15", "I2S0_WS", "PWM0_CHAN3", "I2S1_WS", "", "PROC_RIO", "PIO19", ""},
	{"SPI1_MOSI", "DPI_D16", "I2S0_SDI0", "GPCLK0", "I2S1_SDI0", "", "PROC_RIO", "PIO20", ""},
	{"SPI1_SCLK", "DPI_D17", "I2S0_SDO0", "GPCLK1", "I2S1_SDO0", "", "PROC_RIO", "PIO21", ""},
	{"SD0_CLK", "DPI_D18", "I2S0_SDI1", "SDA3", "I2S1_SDI1", "", "PROC_RIO", "PIO22", ""},
	{"SD0_CMD", "DPI_D19", "I2S0_SDO1", "SCL3", "I2S1_SDO1", "", "PROC_RIO", "PIO23", ""},
	{"SD0_DAT0", "DPI_D20", "I2S0_SDI2", "", "I2S1_SDI2", "", "PROC_RIO", "PIO24", "SPI2_CE1"},
	{"SD0_DAT1", "DPI_D21", "I2S0_SDO2", "MIC_CLK", "I2S1_SDO2", "", "PROC_RIO", "PIO25", "SPI3_CE1"},
	{"SD0_DAT2", "DPI_D22", "I2S0_SDI3", "MIC_DAT0", "I2S1_SDI3", "", "PROC_RIO", "PIO26", "SPI5_CE1"},
	{"SD0_DAT3", "DPI_D23", "I2S0_SDO3", "MIC_DAT1", "I2S1_SDO3", "", "PROC_RIO", "PIO27", "SPI1_CE1"},
}
