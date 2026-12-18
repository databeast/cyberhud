package waveshare_1_44

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7735s"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-1.44",
		Description: "Waveshare 1.44-inch LCD HAT (128x128 ST7735S) with three buttons and joystick",
		Screens: []panels.Screen{{
			Controller: "st7735s",
			Driver: driver.DriverConfig{
				Width:   128,
				Height:  128,
				MADCTL:  driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR,
				XOffset: 2,
				YOffset: 1,
			},
			Orientations: map[driver.Orientation]driver.OrientationConfig{
				driver.OrientationNormal: {MADCTL: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, XOffset: 2, YOffset: 1},
				driver.OrientationFlip:   {MADCTL: driver.MadctlMX | driver.MadctlMV | driver.MadctlBGR, XOffset: 2, YOffset: 1},
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO27, BL: panels.GPIO24},
		}},
		PPI: panels.CalcPPI(128, 128, 1.44),
		Inputs: panels.InputPins{
			Key1:       panels.GPIO21,
			Key2:       panels.GPIO20,
			Key3:       panels.GPIO16,
			JoyUp:      panels.GPIO6,
			JoyDown:    panels.GPIO19,
			JoyLeft:    panels.GPIO5,
			JoyRight:   panels.GPIO26,
			JoyPressed: panels.GPIO13,
		},
	})

	style.RegisterAliases("waveshare-1.44", map[string]string{
		"dashboard": "color-fast-128x160",
		"clock":     "color-fast-128x128",
		"thermal":   "color-fast-128x128-minimal",
		"ticker":    "color-fast-128x128",
		"wifi":      "color-fast-128x128",
		"gpio":      "color-fast-128x128",
		"serial":    "color-fast-128x128",
	})
}
