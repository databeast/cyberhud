package waveshare_2_23_oled_hat

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1305"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	// I2C panel variant
	panels.Register(panels.Definition{
		Name:        "waveshare-2.23-oled-hat-i2c",
		Description: "Waveshare 2.23-inch OLED HAT (128x32 SSD1305) via I2C",
		Screens: []panels.Screen{{
			Controller: "ssd1305",
			Driver: driver.DriverConfig{
				Width:   128,
				Height:  32,
				I2CAddr: 0x3C,
			},
			Orientations: map[driver.Orientation]driver.OrientationConfig{
				driver.OrientationNormal: {},
				driver.OrientationFlip:   {Rotate180: true},
			},
			Wiring: panels.Wiring{I2C: "/dev/i2c-1"},
		}},
		PPI: panels.CalcPPI(128, 32, 2.23),
	})

	// SPI panel variant
	panels.Register(panels.Definition{
		Name:        "waveshare-2.23-oled-hat-spi",
		Description: "Waveshare 2.23-inch OLED HAT (128x32 SSD1305) via SPI",
		Screens: []panels.Screen{{
			Controller: "ssd1305",
			Driver: driver.DriverConfig{
				Width:  128,
				Height: 32,
			},
			Orientations: map[driver.Orientation]driver.OrientationConfig{
				driver.OrientationNormal: {},
				driver.OrientationFlip:   {Rotate180: true},
			},
			Wiring: panels.Wiring{DC: panels.GPIO24, RST: panels.GPIO25, BL: panels.GPIO18},
		}},
		PPI: panels.CalcPPI(128, 32, 2.23),
	})

	style.RegisterAliases("waveshare-2.23-oled-hat-i2c", map[string]string{
		"dashboard": "mono-fast-128x32",
		"clock":     "mono-fast-128x32",
		"thermal":   "mono-fast-128x32-minimal",
		"ticker":    "mono-fast-128x32",
		"gpio":      "mono-fast-128x32",
		"serial":    "mono-fast-128x32",
	})

	style.RegisterAliases("waveshare-2.23-oled-hat-spi", map[string]string{
		"dashboard": "mono-fast-128x32",
		"clock":     "mono-fast-128x32",
		"thermal":   "mono-fast-128x32-minimal",
		"ticker":    "mono-fast-128x32",
		"gpio":      "mono-fast-128x32",
		"serial":    "mono-fast-128x32",
	})
}
