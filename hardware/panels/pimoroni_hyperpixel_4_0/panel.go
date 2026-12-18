package pimoroni_hyperpixel_4_0

import (
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/wayland"
	"github.com/databeast/cyberhud/hardware/panels"
)

// Pimoroni HyperPixel 4.0: a 4.0" 480x800 IPS display driven over the Pi's DPI
// parallel RGB interface, which occupies most of the 40-pin header. The kernel
// drives it as a DRM display (dtoverlay=vc4-kms-dpi-hyperpixel4), and cyberhud
// draws on it through a Wayland compositor, so there is no SPI bus or panel GPIO
// to configure.
//
// One definition covers the plain and the touch variant: they use the same
// overlay, and touch input is not supported yet. Native orientation is 480x800
// portrait.
func init() {
	panels.Register(panels.Definition{
		Name:        "pimoroni-hyperpixel-4.0",
		Description: "Pimoroni HyperPixel 4.0, 480x800 DPI IPS display via Wayland (touch variant supported, touch not yet wired)",
		Screens: []panels.Screen{{
			Controller: "wayland",
			Driver: driver.DriverConfig{
				Width:  480,
				Height: 800,
			},
		}},
		PPI: panels.CalcPPI(480, 800, 4.0),

		// The overlay ships with the Raspberry Pi kernel; it only needs
		// enabling. It also requires vc4-kms-v3d, which Raspberry Pi OS
		// enables by default.
		BootConfig: []string{"dtoverlay=vc4-kms-dpi-hyperpixel4"},
	})
}
