// Pimoroni Display HAT Mini: a 2.0" 320x240 IPS LCD (ST7789V2, SPI) on a Pi
// HAT with four face buttons (A/B/X/Y), an RGB LED and a Qw/ST connector. The
// pinout is fixed, so the GPIO assignments are hardcoded here.
//
// Pinout (from Pimoroni's displayhatmini library):
//   - Display: SPI0 with chip-select on CE1 (GPIO7), DC=GPIO9, backlight=GPIO13.
//     GPIO9 is also SPI0 MISO; the display is write-only so MISO is repurposed.
//   - There is no reset line. The ST7789 driver requires a non-nil RST pin, so
//     an otherwise unused GPIO is assigned as an unwired stand-in; the driver's
//     SWRESET command still initialises the controller.
//   - Buttons (active-low, pulled up): A=GPIO5, B=GPIO6, X=GPIO16, Y=GPIO24.
//   - RGB LED (GPIO17/27/22) is not driven by cyberhud.
//
// The panel is a native 320x240 part that is driven with colour inversion on
// (the ST7789 driver always issues INVON) and no window offset.
package pimoroni_display_hat_mini

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "pimoroni-display-hat-mini",
		Description: "Pimoroni Display HAT Mini (320x240 ST7789) with four buttons",
		Screens: []panels.Screen{{
			Controller: "st7789",
			Driver: driver.DriverConfig{
				Width:  320,
				Height: 240,
				// Pimoroni's library sets MADCTL 0x70 (MX|MV|ML) and turns every
				// frame 180° in software. Doing the 180° in hardware flips both
				// mirror bits: MY|MV|ML (0xB0).
				MADCTL: driver.MadctlRGB | driver.MadctlMY | driver.MadctlMV | driver.MadctlML,
			},
			Wiring: panels.Wiring{SPI: panels.SPI(0, 1), DC: panels.GPIO9, RST: panels.GPIO23, BL: panels.GPIO13},
		}},
		PPI: panels.CalcPPI(320, 240, 2.0),

		Inputs: []input.Input{
			{ID: input.But1, Label: "Button A", Pin: panels.GPIO5},
			{ID: input.But2, Label: "Button B", Pin: panels.GPIO6},
			{ID: input.But3, Label: "Button X", Pin: panels.GPIO16},
			{ID: input.But4, Label: "Button Y", Pin: panels.GPIO24},
		},
	})

	style.RegisterAliases("pimoroni-display-hat-mini", map[string]string{
		"dashboard": "color-fast-320x240",
		"clock":     "color-fast-320x240",
		"thermal":   "color-fast-320x240-overview",
		"ticker":    "color-fast-320x240",
		"wifi":      "color-fast-320x240",
		"gpio":      "color-fast-320x240",
		"serial":    "color-fast-320x240",
	})
}
