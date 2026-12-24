package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// DeviceInfo holds a compact USB identity for bench display.
type DeviceInfo struct {
	Key          string
	VendorID     string
	ProductID    string
	Manufacturer string
	Product      string
	Serial       string
	BusNum       string
	DevNum       string
	DeviceClass  string // Human-readable label ("Storage", "HID", "Hub", etc.)
}

func (d DeviceInfo) identity() string {
	return strings.ToLower(strings.TrimSpace(d.VendorID)) + ":" + strings.ToLower(strings.TrimSpace(d.ProductID)) + ":" + strings.TrimSpace(d.Serial)
}

func Transition(prev map[string]DeviceInfo, curr []DeviceInfo, last Snapshot, now time.Time) (map[string]DeviceInfo, Snapshot, bool) {
	next := make(map[string]DeviceInfo, len(curr))
	for _, dev := range curr {
		next[dev.Key] = dev
	}
	snapshot := last
	changed := false

	for _, dev := range curr {
		prevDev, ok := prev[dev.Key]
		if !ok || prevDev.identity() != dev.identity() {
			snapshot.HasLast = true
			snapshot.Connected = true
			snapshot.Device = dev
			snapshot.LastConnectedAt = now
			changed = true
			break
		}
	}

	if snapshot.HasLast {
		if active, ok := next[snapshot.Device.Key]; ok && active.identity() == snapshot.Device.identity() {
			snapshot.Connected = true
		} else if snapshot.Connected {
			snapshot.Connected = false
			changed = true
		}
	}

	return next, snapshot, changed
}

// ScanDevices is the host's USB devices (host.USBDevices), most recently
// plugged first, without root hubs when the policy hides them.
func ScanDevices(policy Policy) ([]DeviceInfo, error) {
	devs, err := host.USBDevices()
	if err != nil {
		return nil, err
	}
	out := make([]DeviceInfo, 0, len(devs))
	for _, d := range devs {
		if policy.HideRootHubs && isRootHub(d) {
			continue
		}
		out = append(out, DeviceInfo{
			Key:          d.Path,
			VendorID:     d.Vendor.String(),
			ProductID:    d.Product.String(),
			Manufacturer: d.Manufacturer,
			Product:      d.Name,
			Serial:       d.Serial,
			BusNum:       d.Bus,
			DevNum:       d.Dev,
			DeviceClass:  classLabel(d),
		})
	}
	return out, nil
}

// hubClass is the USB hub device class.
const hubClass = 0x09

func isRootHub(d host.USBDevice) bool {
	if strings.Contains(strings.ToLower(d.Name), "root hub") {
		return true
	}
	return d.HasClass && d.Class == hubClass
}

// classLabels maps USB class codes to human-readable labels.
var classLabels = map[uint8]string{
	0x09: "Hub",
	0x08: "Storage",
	0x03: "HID",
	0x01: "Audio",
	0x02: "Network",
	0x07: "Printer",
	0x0e: "Video",
	0xe0: "Wireless",
}

// classLabel is the device's class as a label: the device's own class, or
// for a class defined per interface, its lowest interface's; "Device" when
// neither is known or the class has no label.
func classLabel(d host.USBDevice) string {
	if !d.HasClass {
		return "Device"
	}
	code := d.Class
	if code == 0 {
		if !d.HasIfaceClass {
			return "Device"
		}
		code = d.InterfaceClass
	}
	if label, ok := classLabels[code]; ok {
		return label
	}
	return "Device"
}
