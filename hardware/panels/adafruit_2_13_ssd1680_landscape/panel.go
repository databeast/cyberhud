package adafruit_2_13_ssd1680_landscape

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1680"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "adafruit-2.13-ssd1680",
		Description: "Adafruit 2.13-inch Monochrome E-Ink Bonnet (122x250 SSD1680) with two buttons",
		Screens: []panels.Screen{{
			Controller: "ssd1680",
			Driver: driver.DriverConfig{
				Width:            122,
				Height:           250,
				BusyHigh:         true,
				FullRefreshEvery: 20,
			},
			Orientations: map[driver.Orientation]driver.OrientationConfig{
				driver.OrientationNormal: {},
				driver.OrientationFlip:   {Width: 122, Height: 250, Rotate180: true},
				driver.OrientationCW:     {Width: 250, Height: 122},
				driver.OrientationCCW:    {Width: 250, Height: 122, Rotate180: true},
			},
			Wiring: panels.Wiring{DC: panels.GPIO22, RST: panels.GPIO27, Busy: panels.GPIO17, BL: ""},
		}},
		PPI: panels.CalcPPI(122, 250, 2.13),
		Inputs: []input.Input{
			{ID: input.But1, Label: "Button (GPIO5)", Pin: panels.GPIO5},
			{ID: input.But2, Label: "Button (GPIO6)", Pin: panels.GPIO6},
		},
	})

	style.RegisterAliases("adafruit-2.13-ssd1680", map[string]string{
		"dashboard": "mono-slow-250x122",
		"clock":     "mono-slow-240x135",
		"thermal":   "mono-slow-122x250-overview",
		"ticker":    "mono-slow-122x250",
		"gpio":      "mono-slow-250x122",
		"serial":    "mono-slow-122x250",
	})
}
