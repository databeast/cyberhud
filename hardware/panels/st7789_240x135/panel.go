package st7789_240x135

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "st7789-240x135",
		Description: "Generic ST7789 SPI panel (240x135) without input controls",
		Screens: []panels.Screen{{
			Controller: "st7789",
			Driver: driver.DriverConfig{
				Width:   240,
				Height:  135,
				MADCTL:  driver.MadctlRGB | driver.MadctlMV,
				XOffset: 40,
				YOffset: 53,
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO27, BL: panels.GPIO24},
		}},
	})

	style.RegisterAliases("st7789-240x135", map[string]string{
		"dashboard": "color-fast-240x240",
		"clock":     "color-fast-240x135",
		"thermal":   "color-fast-240x135-minimal",
		"ticker":    "color-fast-240x135",
		"wifi":      "color-fast-240x240",
		"gpio":      "color-fast-240x135",
		"serial":    "color-fast-240x135",
	})
}
