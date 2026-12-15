// Package wayland registers the "wayland" display driver: full-screen output
// through a Wayland compositor rather than through a controller on an SPI or
// I2C bus. It is the output path for panels the kernel already drives as a DRM
// display, such as the Pimoroni HyperPixel 4.0 on DPI.
//
// Opening the driver starts the cage kiosk compositor on the display, owned by
// cyberhud for its whole life, and connects to it as a client. Frames are
// copied into shared-memory buffers (wl_shm) and shown on one full-screen
// xdg-shell window. The client speaks the Wayland wire protocol directly; it
// implements only the core protocol and xdg-shell, which is all it needs.
package wayland

import (
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
)

func init() {
	driver.Register(driver.Definition{
		ID:         "wayland",
		Title:      "Wayland",
		Summary:    "Full-screen output through the cage Wayland compositor on a DRM display (DPI, HDMI).",
		Monochrome: false,
		ColorDepth: driver.DepthColor,
		Capability: textlayout.CapColorFast,
		OptionDefs: []driver.OptionDefinition{
			{Key: "width", Type: "int", Summary: "Output width in pixels, used if the compositor leaves the size to the client.", Default: "480"},
			{Key: "height", Type: "int", Summary: "Output height in pixels, used if the compositor leaves the size to the client.", Default: "800"},
		},
		NewHost: open,
	})
}
