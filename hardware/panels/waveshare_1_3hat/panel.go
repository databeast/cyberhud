package waveshare_1_3hat

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/input"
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
		Inputs: []input.Input{
			// Same input pinout as the Waveshare 1.44inch LCD HAT.
			{ID: input.Up, Label: "Joystick up", Pin: panels.GPIO6},
			{ID: input.Down, Label: "Joystick down", Pin: panels.GPIO19},
			{ID: input.OK, Label: "Joystick press", Pin: panels.GPIO13},
			{ID: input.But1, Label: "KEY1", Pin: panels.GPIO21},
			{ID: input.But2, Label: "KEY2", Pin: panels.GPIO20},
			{ID: input.But3, Label: "KEY3", Pin: panels.GPIO16},
			{ID: input.Left, Label: "Joystick left", Pin: panels.GPIO5},
			{ID: input.Right, Label: "Joystick right", Pin: panels.GPIO26},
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
