//go:build linux

package host

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// SPIDevices returns every SPI chip select the kernel has a device for, in
// bus and chip select order. Any user can read these.
func SPIDevices() []SPIDevice { return spiDevicesAt(sysRoot) }

// I2CDevices returns every device the kernel knows on an I2C bus, in bus and
// address order. Any user can read these.
func I2CDevices() []I2CDevice { return i2cDevicesAt(sysRoot) }

// I2CClock returns the clock rate I2C bus n runs at, from the device tree,
// and whether the kernel exposes one.
func I2CClock(n int) (Frequency, bool) { return i2cClockAt(sysRoot, n) }

func spiDevicesAt(root string) []SPIDevice {
	dir := filepath.Join(root, "bus", "spi", "devices")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []SPIDevice
	for _, e := range entries {
		var d SPIDevice
		if _, err := fmt.Sscanf(e.Name(), "spi%d.%d", &d.Bus, &d.ChipSelect); err != nil {
			continue
		}
		d.Driver = driverOf(filepath.Join(dir, e.Name()))
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bus != out[j].Bus {
			return out[i].Bus < out[j].Bus
		}
		return out[i].ChipSelect < out[j].ChipSelect
	})
	return out
}

func i2cDevicesAt(root string) []I2CDevice {
	dir := filepath.Join(root, "bus", "i2c", "devices")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []I2CDevice
	for _, e := range entries {
		// A device is "<bus>-<4 hex digit address>"; adapters are "i2c-<bus>".
		busText, addrText, ok := strings.Cut(e.Name(), "-")
		if !ok || len(addrText) != 4 {
			continue
		}
		bus, err := strconv.Atoi(busText)
		if err != nil {
			continue
		}
		addr, err := strconv.ParseUint(addrText, 16, 16)
		if err != nil {
			continue
		}
		path := filepath.Join(dir, e.Name())
		name, _ := os.ReadFile(filepath.Join(path, "name"))
		out = append(out, I2CDevice{
			Bus:    bus,
			Addr:   uint16(addr),
			Name:   strings.TrimSpace(string(name)),
			Driver: driverOf(path),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bus != out[j].Bus {
			return out[i].Bus < out[j].Bus
		}
		return out[i].Addr < out[j].Addr
	})
	return out
}

func i2cClockAt(root string, n int) (Frequency, bool) {
	// Device tree properties are big-endian 32-bit cells.
	b, err := os.ReadFile(filepath.Join(root, "class", "i2c-adapter", fmt.Sprintf("i2c-%d", n), "of_node", "clock-frequency"))
	if err != nil || len(b) < 4 {
		return 0, false
	}
	return Frequency(binary.BigEndian.Uint32(b)), true
}

// driverOf is the name of the driver bound to the sysfs device at path, ""
// when none is.
func driverOf(path string) string {
	target, err := os.Readlink(filepath.Join(path, "driver"))
	if err != nil {
		return ""
	}
	return filepath.Base(target)
}
