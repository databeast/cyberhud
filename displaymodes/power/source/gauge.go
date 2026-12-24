package source

import (
	"fmt"
	"math"

	"periph.io/x/conn/v3/i2c"
	"periph.io/x/conn/v3/i2c/i2creg"
	"periph.io/x/conn/v3/physic"
	"periph.io/x/conn/v3/spi"
	"periph.io/x/conn/v3/spi/spireg"
	"periph.io/x/devices/v3/ads1x15"
	"periph.io/x/devices/v3/ina219"

	"github.com/databeast/cyberhud/runtime/host"
)

// GaugeChip is a battery gauge chip the mode can read.
type GaugeChip string

// The supported gauge chips.
const (
	// GaugeNone reads no external gauge: the battery, if any, comes from the
	// kernel's power supplies.
	GaugeNone GaugeChip = "none"
	// GaugeADS1115 is a 16-bit I2C ADC. It measures the cell through a
	// voltage divider.
	GaugeADS1115 GaugeChip = "ads1115"
	// GaugeADS1015 is the 12-bit version of the ADS1115.
	GaugeADS1015 GaugeChip = "ads1015"
	// GaugeINA219 is an I2C power monitor: bus voltage and, across its shunt,
	// current.
	GaugeINA219 GaugeChip = "ina219"
	// GaugeMAX17048 is an I2C fuel gauge: cell voltage and state of charge.
	GaugeMAX17048 GaugeChip = "max17048"
	// GaugeMCP3008 is a 10-bit SPI ADC. It measures the cell through a
	// voltage divider.
	GaugeMCP3008 GaugeChip = "mcp3008"
)

// GaugeChips lists the supported chips, "none" first.
var GaugeChips = []GaugeChip{GaugeNone, GaugeADS1115, GaugeADS1015, GaugeINA219, GaugeMAX17048, GaugeMCP3008}

// GaugeConfig says which gauge chip is wired to the host and how. The zero
// value of each field but Chip means the chip's own default.
type GaugeConfig struct {
	Chip GaugeChip
	// Bus is the I2C or SPI bus the chip is on, as periph names it
	// ("/dev/i2c-1", "1", "SPI0.0"). Empty is the default bus.
	Bus string
	// Addr is the chip's 7-bit I2C address. Zero is the chip's default.
	Addr int
	// Channel is the ADC input the cell is on: 0 to 3 on an ADS1x15, 0 to 7
	// on an MCP3008.
	Channel int
	// Divider is the ratio of the cell voltage to the voltage at the ADC
	// input: 2 for two equal resistors. It applies to the ADS1x15 and the
	// MCP3008, which measure the cell through a divider.
	Divider float64
	// Shunt is the INA219's shunt resistor, in milliohms.
	Shunt int
}

// DefaultGaugeConfig is no gauge, with the defaults the chips share.
func DefaultGaugeConfig() GaugeConfig {
	return GaugeConfig{Chip: GaugeNone, Divider: 1, Shunt: 100}
}

// Enabled reports whether a gauge chip is configured.
func (c GaugeConfig) Enabled() bool { return c.Chip != "" && c.Chip != GaugeNone }

// gaugeOpener opens the gauge a config describes. Tests replace it so no test
// touches a bus.
type gaugeOpener func(GaugeConfig) (Gauge, error)

// openGauge is the production opener.
var openGauge gaugeOpener = openHardwareGauge

func openHardwareGauge(c GaugeConfig) (Gauge, error) {
	switch c.Chip {
	case GaugeADS1115, GaugeADS1015:
		return openADS(c)
	case GaugeINA219:
		return openINA219(c)
	case GaugeMAX17048:
		return openMAX17048(c)
	case GaugeMCP3008:
		return openMCP3008(c)
	}
	return nil, fmt.Errorf("no gauge chip %q", c.Chip)
}

// addrOr is addr, or def when addr is zero.
func addrOr(addr int, def uint16) uint16 {
	if addr == 0 {
		return def
	}
	return uint16(addr)
}

// dividerOf is the divider ratio, 1 when unset.
func dividerOf(c GaugeConfig) float64 {
	if c.Divider < 1 {
		return 1
	}
	return c.Divider
}

// volts is a periph electric potential as Volts.
func volts(v physic.ElectricPotential) host.Volts {
	return host.Volts(float64(v) / float64(physic.Volt))
}

// ── ADS1015 / ADS1115 ──────────────────────────────────────────────────────

// adsFullScale is the input range the ADS1x15 is configured for: its ±4.096 V
// step, the smallest that holds a divided cell on a 3.3 V board.
const adsFullScale = 4096 * physic.MilliVolt

type adsGauge struct {
	name    string
	bus     i2c.BusCloser
	dev     *ads1x15.Dev
	pin     ads1x15.PinADC
	divider float64
}

func openADS(c GaugeConfig) (Gauge, error) {
	if c.Channel < 0 || c.Channel > 3 {
		return nil, fmt.Errorf("%s has channels 0 to 3, not %d", c.Chip, c.Channel)
	}
	bus, err := i2creg.Open(c.Bus)
	if err != nil {
		return nil, err
	}
	opts := &ads1x15.Opts{I2cAddress: addrOr(c.Addr, ads1x15.I2CAddr)}
	var dev *ads1x15.Dev
	name := "ADS1115"
	if c.Chip == GaugeADS1015 {
		name = "ADS1015"
		dev, err = ads1x15.NewADS1015(bus, opts)
	} else {
		dev, err = ads1x15.NewADS1115(bus, opts)
	}
	if err != nil {
		_ = bus.Close()
		return nil, err
	}
	pin, err := dev.PinForChannel(ads1x15.Channel0+ads1x15.Channel(c.Channel), adsFullScale, physic.Hertz, ads1x15.BestQuality)
	if err != nil {
		_ = dev.Halt()
		_ = bus.Close()
		return nil, err
	}
	return &adsGauge{name: name, bus: bus, dev: dev, pin: pin, divider: dividerOf(c)}, nil
}

func (g *adsGauge) Name() string { return g.name }

func (g *adsGauge) Read() (GaugeReading, error) {
	s, err := g.pin.Read()
	if err != nil {
		return GaugeReading{}, err
	}
	return GaugeReading{Voltage: volts(s.V) * host.Volts(g.divider)}, nil
}

func (g *adsGauge) Close() error {
	_ = g.dev.Halt()
	return g.bus.Close()
}

// ── INA219 ─────────────────────────────────────────────────────────────────

// ina219MaxCurrent is the current the INA219 is calibrated to measure.
const ina219MaxCurrent = 3200 * physic.MilliAmpere

type inaGauge struct {
	bus i2c.BusCloser
	dev *ina219.Dev
}

func openINA219(c GaugeConfig) (Gauge, error) {
	bus, err := i2creg.Open(c.Bus)
	if err != nil {
		return nil, err
	}
	shunt := c.Shunt
	if shunt < 1 {
		shunt = 100
	}
	dev, err := ina219.New(bus, &ina219.Opts{
		Address:       int(addrOr(c.Addr, 0x40)),
		SenseResistor: physic.ElectricResistance(shunt) * physic.MilliOhm,
		MaxCurrent:    ina219MaxCurrent,
	})
	if err != nil {
		_ = bus.Close()
		return nil, err
	}
	return &inaGauge{bus: bus, dev: dev}, nil
}

func (g *inaGauge) Name() string { return "INA219" }

func (g *inaGauge) Read() (GaugeReading, error) {
	pm, err := g.dev.Sense()
	if err != nil {
		return GaugeReading{}, err
	}
	return GaugeReading{
		Voltage:    volts(pm.Voltage),
		Current:    host.Amps(float64(pm.Current) / float64(physic.Ampere)),
		HasCurrent: true,
	}, nil
}

func (g *inaGauge) Close() error { return g.bus.Close() }

// ── MAX17048 ───────────────────────────────────────────────────────────────

// The MAX17048's registers and scale: VCELL is 78.125 uV a step, and SOC is
// whole percent in its high byte and 1/256 percent in its low byte.
const (
	max17048Addr     = 0x36
	max17048RegVCell = 0x02
	max17048RegSOC   = 0x04
	max17048VCellLSB = 78.125e-6
)

type maxGauge struct {
	bus i2c.BusCloser
	dev *i2c.Dev
}

func openMAX17048(c GaugeConfig) (Gauge, error) {
	bus, err := i2creg.Open(c.Bus)
	if err != nil {
		return nil, err
	}
	g := &maxGauge{bus: bus, dev: &i2c.Dev{Bus: bus, Addr: addrOr(c.Addr, max17048Addr)}}
	// Read once so a chip that is not there fails here rather than on every
	// sample.
	if _, err := g.Read(); err != nil {
		_ = bus.Close()
		return nil, err
	}
	return g, nil
}

func (g *maxGauge) Name() string { return "MAX17048" }

func (g *maxGauge) reg(r byte) (hi, lo byte, err error) {
	var b [2]byte
	if err := g.dev.Tx([]byte{r}, b[:]); err != nil {
		return 0, 0, err
	}
	return b[0], b[1], nil
}

func (g *maxGauge) Read() (GaugeReading, error) {
	vh, vl, err := g.reg(max17048RegVCell)
	if err != nil {
		return GaugeReading{}, err
	}
	sh, sl, err := g.reg(max17048RegSOC)
	if err != nil {
		return GaugeReading{}, err
	}
	soc := float64(sh) + float64(sl)/256
	return GaugeReading{
		Voltage:   host.Volts(float64(uint16(vh)<<8|uint16(vl)) * max17048VCellLSB),
		Charge:    host.Percent(math.Round(math.Min(100, soc))),
		HasCharge: true,
	}, nil
}

func (g *maxGauge) Close() error { return g.bus.Close() }

// ── MCP3008 ────────────────────────────────────────────────────────────────

// The MCP3008 samples against its reference, which on a Pi is the 3.3 V rail.
const (
	mcp3008Vref  = 3.3
	mcp3008Steps = 1024
	mcp3008Clock = physic.MegaHertz
)

type mcpGauge struct {
	port    spi.PortCloser
	conn    spi.Conn
	channel int
	divider float64
}

func openMCP3008(c GaugeConfig) (Gauge, error) {
	if c.Channel < 0 || c.Channel > 7 {
		return nil, fmt.Errorf("mcp3008 has channels 0 to 7, not %d", c.Channel)
	}
	port, err := spireg.Open(c.Bus)
	if err != nil {
		return nil, err
	}
	conn, err := port.Connect(mcp3008Clock, spi.Mode0, 8)
	if err != nil {
		_ = port.Close()
		return nil, err
	}
	return &mcpGauge{port: port, conn: conn, channel: c.Channel, divider: dividerOf(c)}, nil
}

func (g *mcpGauge) Name() string { return "MCP3008" }

func (g *mcpGauge) Read() (GaugeReading, error) {
	// Start bit, then single-ended mode and the channel, then clock the
	// result out: ten bits across the last two bytes.
	w := []byte{0x01, byte(0x80 | g.channel<<4), 0x00}
	r := make([]byte, len(w))
	if err := g.conn.Tx(w, r); err != nil {
		return GaugeReading{}, err
	}
	raw := int(r[1]&0x03)<<8 | int(r[2])
	v := float64(raw) / mcp3008Steps * mcp3008Vref * g.divider
	return GaugeReading{Voltage: host.Volts(v)}, nil
}

func (g *mcpGauge) Close() error { return g.port.Close() }
