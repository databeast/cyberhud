package pimoroni_hyperpixel_4_0

import (
	"fmt"

	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/wayland"
	"github.com/databeast/cyberhud/hardware/panels"
)

// Pimoroni HyperPixel 4.0: a 4.0" 480x800 IPS display driven over the Pi's DPI
// parallel RGB interface, which occupies most of the 40-pin header. The kernel
// drives it as a DRM display (dtoverlay=vc4-kms-dpi-hyperpixel4), and cyberhud
// draws on it through a Wayland compositor, so there is no SPI bus or panel GPIO
// for cyberhud to configure. The pins the overlay takes are declared as kernel
// pins, so the pin report and the GPIO modes know the header is in use.
//
// One definition covers the plain and the touch variant: they use the same
// overlay, and touch input is not supported yet. Native orientation is 480x800
// portrait.
// kernelPins is every header pin the vc4-kms-dpi-hyperpixel4 overlay takes,
// which is all of them:
//   - the 18-bit DPI bus (dpi_18bit_cpadhi_gpio0): GPIO 0-9, 12-17, 20-25;
//   - the bit-banged SPI that initialises the panel: SCLK 27, MOSI 26, CS 18
//     (GPIO27 is also the touch controller's interrupt);
//   - the backlight, GPIO19;
//   - the bit-banged I2C of the touch controller: SDA 10, SCL 11.
func kernelPins() []panels.PinAssignment {
	var pins []panels.PinAssignment
	for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 17, 20, 21, 22, 23, 24, 25} {
		pins = append(pins, panels.PinAssignment{Label: "dpi", GPIO: fmt.Sprintf("GPIO%d", n)})
	}
	return append(pins,
		panels.PinAssignment{Label: "initsclk", GPIO: panels.GPIO27},
		panels.PinAssignment{Label: "initmosi", GPIO: panels.GPIO26},
		panels.PinAssignment{Label: "initcs", GPIO: panels.GPIO18},
		panels.PinAssignment{Label: "bl", GPIO: panels.GPIO19},
		panels.PinAssignment{Label: "touchsda", GPIO: panels.GPIO10},
		panels.PinAssignment{Label: "touchscl", GPIO: panels.GPIO11},
	)
}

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
			Wiring: panels.Wiring{Kernel: kernelPins()},
		}},
		PPI: panels.CalcPPI(480, 800, 4.0),

		// The overlay ships with the Raspberry Pi kernel; it only needs
		// enabling. It also requires vc4-kms-v3d, which Raspberry Pi OS
		// enables by default.
		BootConfig: []string{"dtoverlay=vc4-kms-dpi-hyperpixel4"},
	})
}
