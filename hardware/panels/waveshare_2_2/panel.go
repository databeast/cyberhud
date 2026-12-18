package waveshare_2_2

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-2.2",
		Description: "Waveshare 2.2-inch SPI display (320x240 ST7789) without onboard inputs",
		Screens: []panels.Screen{{
			Controller: "st7789",
			Driver: driver.DriverConfig{
				Width:  320,
				Height: 240,
				MADCTL: driver.MadctlRGB | driver.MadctlMV,
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO27, BL: panels.GPIO24},
		}},
		PPI: panels.CalcPPI(320, 240, 2.2),
	})

	style.RegisterAliases("waveshare-2.2", map[string]string{
		"dashboard": "color-fast-320x240",
		"clock":     "color-fast-320x240",
		"thermal":   "color-fast-320x240-overview",
		"ticker":    "color-fast-320x240",
		"wifi":      "color-fast-320x240",
		"gpio":      "color-fast-320x240",
		"serial":    "color-fast-320x240",
	})
}
