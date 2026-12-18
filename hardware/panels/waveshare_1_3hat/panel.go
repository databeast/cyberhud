package waveshare_1_3hat

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-1.3hat",
		Description: "Waveshare 1.3-inch LCD HAT (240x240 ST7789) with buttons and joystick",
		Screens: []panels.Screen{{
			Controller: "st7789",
			Driver: driver.DriverConfig{
				Width:  240,
				Height: 240,
				MADCTL: driver.MadctlRGB | driver.MadctlMX,
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO27, BL: panels.GPIO24},
		}},
		PPI: panels.CalcPPI(240, 240, 1.3),
		Inputs: panels.InputPins{
			Key1:       panels.GPIO5,
			Key2:       panels.GPIO6,
			Key3:       panels.GPIO13,
			JoyUp:      panels.GPIO19,
			JoyDown:    panels.GPIO21,
			JoyLeft:    panels.GPIO16,
			JoyRight:   panels.GPIO20,
			JoyPressed: panels.GPIO26,
		},
	})

	style.RegisterAliases("waveshare-1.3hat", map[string]string{
		"dashboard": "color-fast-240x240",
		"clock":     "color-fast-240x240",
		"thermal":   "color-fast-240x240-overview",
		"ticker":    "color-fast-240x240",
		"wifi":      "color-fast-240x240",
		"gpio":      "color-fast-240x240",
		"serial":    "color-fast-240x240",
	})
}
