package panels

import (
	"fmt"
	"strconv"
	"strings"
)

// Controller names a display controller: the ID of a registered driver
// (hardware/driver), e.g. "st7789".
type Controller string

// Normal is the controller lowercased and trimmed, as drivers are registered.
func (c Controller) Normal() Controller {
	return Controller(strings.ToLower(strings.TrimSpace(string(c))))
}

// SPIDevice is a Linux SPI device: bus and chip select, written "SPI<bus>.<cs>".
// The zero value is SPI0.0, the platform default.
type SPIDevice struct{ Bus, CS uint8 }

// SPI is the SPI device on bus with chip select cs.
func SPI(bus, cs uint8) SPIDevice { return SPIDevice{Bus: bus, CS: cs} }

// String is the device as periph names it, "SPI<bus>.<cs>".
func (d SPIDevice) String() string { return fmt.Sprintf("SPI%d.%d", d.Bus, d.CS) }

// IsZero reports whether d is the zero value, the platform default SPI0.0.
func (d SPIDevice) IsZero() bool { return d == SPIDevice{} }

// ParseSPIDevice parses "SPI<bus>.<cs>" (any case).
func ParseSPIDevice(s string) (SPIDevice, error) {
	t := strings.ToUpper(strings.TrimSpace(s))
	rest, ok := strings.CutPrefix(t, "SPI")
	bus, cs, dot := strings.Cut(rest, ".")
	if !ok || !dot {
		return SPIDevice{}, fmt.Errorf("SPI device %q: want SPI<bus>.<cs>", s)
	}
	b, err1 := strconv.ParseUint(bus, 10, 8)
	c, err2 := strconv.ParseUint(cs, 10, 8)
	if err1 != nil || err2 != nil {
		return SPIDevice{}, fmt.Errorf("SPI device %q: want SPI<bus>.<cs>", s)
	}
	return SPIDevice{Bus: uint8(b), CS: uint8(c)}, nil
}

// Pin is a GPIO pin name, e.g. "GPIO25"; "" is not wired.
type Pin string

// Rotation is a clockwise rotation in degrees: 0, 90, 180 or 270.
type Rotation int

const (
	Rot0   Rotation = 0
	Rot90  Rotation = 90
	Rot180 Rotation = 180
	Rot270 Rotation = 270
)

// Valid reports whether r is one of the four rotations.
func (r Rotation) Valid() bool { return r == Rot0 || r == Rot90 || r == Rot180 || r == Rot270 }

// Quarter reports whether r turns the panel on its side (90 or 270), so its
// logical size is the transpose of its hardware size.
func (r Rotation) Quarter() bool { return r == Rot90 || r == Rot270 }

// ParseRotation is the rotation of deg degrees, an error for any other value.
func ParseRotation(deg int) (Rotation, error) {
	if r := Rotation(deg); r.Valid() {
		return r, nil
	}
	return 0, fmt.Errorf("rotation %d: want 0, 90, 180 or 270", deg)
}

// Position is a screen's top-left corner in the panel's virtual display.
type Position struct{ X, Y int }

// Wiring is how a screen is connected: its bus and its control pins.
type Wiring struct {
	// SPI is the screen's SPI device; I2C its I2C bus (e.g. "/dev/i2c-1",
	// empty for the system default) for an I2C controller.
	SPI SPIDevice
	I2C string
	// DC, RST, Busy and BL are the data/command, reset, busy and backlight
	// pins; "" is not wired.
	DC, RST, Busy, BL Pin
}

// ModePolicy is which display modes a screen offers.
type ModePolicy struct {
	// Excluded are modes the screen never shows.
	Excluded []string
	// Default is the mode the screen prefers, "" for the standard choice.
	Default string
	// InputEnabled marks the screen as the one the panel's inputs drive.
	InputEnabled bool
}
