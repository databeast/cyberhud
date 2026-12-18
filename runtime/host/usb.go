package host

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// USBRoot is the sysfs directory the host's USB devices are listed under. A
// watcher for plug events watches it.
const USBRoot = "/sys/bus/usb/devices"

// USBID is a USB vendor or product ID.
type USBID uint16

// String is the ID as four upper-case hex digits.
func (id USBID) String() string {
	s := strings.ToUpper(strconv.FormatUint(uint64(id), 16))
	return strings.Repeat("0", max(0, 4-len(s))) + s
}

// USBDevice is one USB device as sysfs lists it.
type USBDevice struct {
	// Path is the device's sysfs directory name, e.g. "1-1.2".
	Path            string
	Vendor, Product USBID
	// Manufacturer, Name and Serial are the device's strings; empty when it
	// reports none.
	Manufacturer, Name, Serial string
	// Bus and Dev are the device's bus and device numbers.
	Bus, Dev string
	Speed    string
	// Class is the device's class code (bDeviceClass), and HasClass whether
	// it reported one. A class of 0 means the class is per interface;
	// InterfaceClass is then the lowest-numbered interface's, when it has one.
	Class          uint8
	HasClass       bool
	InterfaceClass uint8
	HasIfaceClass  bool
	// Changed is when sysfs last changed the device's directory: the most
	// recently plugged device has the latest.
	Changed time.Time
}

// USBDevices lists the host's USB devices from sysfs, one per device
// directory (interfaces and duplicate links skipped), newest Changed first and
// by Path within a tie. A device without both IDs is not listed.
func USBDevices() ([]USBDevice, error) { return usbDevicesAt(USBRoot) }

// usbDevicesAt is USBDevices over the sysfs device list at root, the seam a
// test points at a fake tree.
func usbDevicesAt(root string) ([]USBDevice, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []USBDevice
	seen := map[string]bool{}
	for _, ent := range entries {
		name := strings.TrimSpace(ent.Name())
		if name == "" || strings.Contains(name, ":") {
			continue // an interface, not a device
		}
		dir := filepath.Join(root, name)
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			resolved = dir
		}
		if seen[resolved] {
			continue
		}
		seen[resolved] = true
		vendor, okV := hexID(readAttr(dir, "idVendor"))
		product, okP := hexID(readAttr(dir, "idProduct"))
		if !okV || !okP {
			continue
		}
		d := USBDevice{
			Path:         name,
			Vendor:       vendor,
			Product:      product,
			Manufacturer: readAttr(dir, "manufacturer"),
			Name:         readAttr(dir, "product"),
			Serial:       readAttr(dir, "serial"),
			Bus:          readAttr(dir, "busnum"),
			Dev:          readAttr(dir, "devnum"),
			Speed:        readAttr(dir, "speed"),
		}
		d.Class, d.HasClass = classCode(readAttr(dir, "bDeviceClass"))
		if d.HasClass && d.Class == 0 {
			d.InterfaceClass, d.HasIfaceClass = lowestInterfaceClass(dir)
		}
		if fi, err := os.Stat(dir); err == nil {
			d.Changed = fi.ModTime()
		}
		out = append(out, d)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Changed.Equal(out[j].Changed) {
			return out[i].Path < out[j].Path
		}
		return out[i].Changed.After(out[j].Changed)
	})
	return out, nil
}

func readAttr(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// hexID parses a sysfs ID ("0bda"); false for an empty or malformed one.
func hexID(s string) (USBID, bool) {
	if s == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(s, 16, 16)
	if err != nil {
		return 0, false
	}
	return USBID(v), true
}

// classCode parses a sysfs class code ("09", "0x09", "9").
func classCode(raw string) (uint8, bool) {
	raw = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), "0x")
	if raw == "" {
		return 0, false
	}
	v, err := strconv.ParseUint(raw, 16, 8)
	if err != nil {
		return 0, false
	}
	return uint8(v), true
}

// lowestInterfaceClass is the class of the device's lowest-numbered
// interface (subdirectories named like "1-2:1.0").
func lowestInterfaceClass(dir string) (uint8, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, false
	}
	best, bestName := -1, ""
	for _, ent := range entries {
		name := ent.Name()
		if !strings.Contains(name, ":") {
			continue
		}
		dot := strings.LastIndex(name, ".")
		if dot < 0 || dot >= len(name)-1 {
			continue
		}
		n, err := strconv.Atoi(name[dot+1:])
		if err != nil {
			continue
		}
		if best < 0 || n < best {
			best, bestName = n, name
		}
	}
	if best < 0 {
		return 0, false
	}
	return classCode(readAttr(filepath.Join(dir, bestName), "bInterfaceClass"))
}
