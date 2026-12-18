package adafruit_15x7_charlieplex

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/is31fl3731"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "adafruit-15x7-charlieplex",
		Description: "Adafruit 15x7 CharliePlex LED Matrix FeatherWing (IS31FL3731)",
		Screens: []panels.Screen{{
			Controller: "is31fl3731",
			Driver: driver.DriverConfig{
				Width:  15,
				Height: 7,
				Layout: "charlie-wing",
			},
			Wiring: panels.Wiring{DC: "", RST: "", Busy: "", BL: ""},
		}},
	})

	style.RegisterAliases("adafruit-15x7-charlieplex", map[string]string{
		"serial": "grayscale-fast-15x7",
	})
}
