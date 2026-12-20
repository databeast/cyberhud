package waveshare_1_3_oled_hat

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/sh1106"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-1.3-oled-hat",
		Description: "Waveshare 1.3-inch OLED HAT (128x64 SH1106) with three buttons and D-pad",
		Screens: []panels.Screen{{
			Controller: "sh1106",
			Driver: driver.DriverConfig{
				Width:     128,
				Height:    64,
				ColOffset: 2,
			},
			Wiring: panels.Wiring{DC: panels.GPIO24, RST: panels.GPIO25, BL: ""},
		}},
		PPI: panels.CalcPPI(128, 64, 1.3),
		Inputs: []input.Input{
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

	style.RegisterAliases("waveshare-1.3-oled-hat", map[string]string{
		"dashboard": "mono-fast-128x64",
		"clock":     "mono-fast-128x64",
		"thermal":   "mono-fast-128x64-overview",
		"ticker":    "mono-fast-128x64",
		"wifi":      "mono-fast-128x64",
		"gpio":      "mono-fast-128x64",
		"serial":    "mono-fast-128x64",
		"usb":       "mono-slow-128x64",
	})
}
