package st7789_240x240

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "st7789-240x240",
		Description: "Generic ST7789 SPI panel (240x240) without input controls",
		Screens: []panels.Screen{{
			Controller: "st7789",
			Driver: driver.DriverConfig{
				Width:  240,
				Height: 240,
				MADCTL: driver.MadctlRGB | driver.MadctlMX,
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO27, BL: panels.GPIO24},
		}},
	})

	style.RegisterAliases("st7789-240x240", map[string]string{
		"dashboard": "color-fast-240x240",
		"clock":     "color-fast-240x240",
		"thermal":   "color-fast-240x240-overview",
		"ticker":    "color-fast-240x240",
		"wifi":      "color-fast-240x240",
		"gpio":      "color-fast-240x240",
		"serial":    "color-fast-240x240",
	})
}
