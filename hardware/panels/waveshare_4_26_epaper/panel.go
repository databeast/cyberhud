package waveshare_4_26_epaper

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/epd4in26"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-4.26-epaper",
		Description: "Waveshare 4.26-inch E-Paper HAT (800x480 B/W) with SPI interface",
		Screens: []panels.Screen{{
			Controller: "epd4in26",
			Driver: driver.DriverConfig{
				Width:  800,
				Height: 480,
			},
			Orientations: map[driver.Orientation]driver.OrientationConfig{
				driver.OrientationNormal: {},
				driver.OrientationFlip:   {Rotate180: true},
			},
			Wiring: panels.Wiring{DC: panels.GPIO25, RST: panels.GPIO17, Busy: panels.GPIO24, BL: ""},
		}},
		PPI: panels.CalcPPI(800, 480, 4.26),
	})

	style.RegisterAliases("waveshare-4.26-epaper", map[string]string{
		"dashboard": "mono-slow-800x480",
		"clock":     "mono-slow-800x480",
		"thermal":   "mono-slow-800x480-overview",
		"ticker":    "mono-slow-800x480",
		"gpio":      "mono-slow-800x480",
		"serial":    "mono-slow-800x480",
	})
}
