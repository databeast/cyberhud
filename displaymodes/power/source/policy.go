package source

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Accent is the color of a healthy power state.
type Accent = sharedcolor.AccentName

// Accents is the accent codec: the standard accents.
var Accents = policykit.Enum(sharedcolor.StandardAccents...)

// Policy captures all runtime-configurable parameters for the power mode.
type Policy struct {
	// Substyle is "" (automatic) or one of the registry's sub-styles.
	Substyle string
	// ColorAccent is the color of a healthy power state; faults use the
	// warning and critical colors whatever the accent.
	ColorAccent Accent
	// LowBattery is the charge percentage at or below which the battery is
	// reported low.
	LowBattery int
	// Gauge is the external battery gauge wired to the host, if any.
	Gauge GaugeConfig
}

// DefaultLowBattery is the default low-battery threshold, in percent.
const DefaultLowBattery = 20

// DefaultPolicy returns the default power policy.
func DefaultPolicy() Policy {
	return Policy{ColorAccent: "green", LowBattery: DefaultLowBattery, Gauge: DefaultGaugeConfig()}
}

// GaugeChipCodec is the gauge chip codec: the supported chips.
var GaugeChipCodec = policykit.Enum(GaugeChips...)

// gaugeKeys declare the gauge's keys, which the policy nests.
var gaugeKeys = []policykit.Key[GaugeConfig]{
	policykit.Field("gauge", GaugeChipCodec, func(c *GaugeConfig) *GaugeChip { return &c.Chip },
		"External battery gauge chip: ads1115, ads1015, ina219, max17048, mcp3008, or none."),
	policykit.Field("gauge_bus", policykit.String(nil), func(c *GaugeConfig) *string { return &c.Bus },
		"I2C or SPI bus the gauge is on, such as /dev/i2c-1 or SPI0.0; empty is the default bus."),
	policykit.Field("gauge_addr", policykit.Int(0, 127), func(c *GaugeConfig) *int { return &c.Addr },
		"Gauge I2C address; 0 is the chip's default."),
	policykit.Field("gauge_channel", policykit.Int(0, 7), func(c *GaugeConfig) *int { return &c.Channel },
		"ADC input the cell is on: 0 to 3 on an ADS1x15, 0 to 7 on an MCP3008."),
	policykit.Field("gauge_divider", policykit.Float(1, 16), func(c *GaugeConfig) *float64 { return &c.Divider },
		"Ratio of cell voltage to ADC input voltage, for the ADS1x15 and MCP3008."),
	policykit.Field("gauge_shunt", policykit.Int(1, 10000), func(c *GaugeConfig) *int { return &c.Shunt },
		"INA219 shunt resistor, in milliohms."),
}

// Keys is the policy's declaration, less the substyle key: its values come
// from the mode's style registry, so the mode adds it.
var Keys = []policykit.Key[Policy]{
	policykit.Field("color_accent", Accents, func(p *Policy) *Accent { return &p.ColorAccent },
		"Accent color of a healthy power state."),
	policykit.Field("low_battery", policykit.Int(1, 99), func(p *Policy) *int { return &p.LowBattery },
		"Battery charge percentage at or below which the battery is reported low."),
	policykit.Nest(func(p *Policy) *GaugeConfig { return &p.Gauge }, gaugeKeys...),
}
