package host

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// writeDevice writes a fake sysfs device directory under root.
func writeDevice(t *testing.T, root, name string, attrs map[string]string, changed time.Time) {
	t.Helper()
	dir := filepath.Join(root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for k, v := range attrs {
		if err := os.WriteFile(filepath.Join(dir, k), []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chtimes(dir, changed, changed); err != nil {
		t.Fatal(err)
	}
}

func TestUSBDevicesFromFakeSysfs(t *testing.T) {
	root := t.TempDir()
	old, recent := time.Unix(1000, 0), time.Unix(2000, 0)
	// Interfaces live in the device's own directory, as in sysfs (the root's
	// entries are links into the device tree). They are written first so the
	// device directory's time is the one set last.
	writeDevice(t, root, filepath.Join("1-1", "1-1:1.1"), map[string]string{"bInterfaceClass": "03"}, old)
	writeDevice(t, root, filepath.Join("1-1", "1-1:1.0"), map[string]string{"bInterfaceClass": "02"}, old)
	writeDevice(t, root, "1-1", map[string]string{
		"idVendor": "0bda", "idProduct": "8153", "manufacturer": "Realtek",
		"product": "USB Ethernet", "serial": "0001", "busnum": "1", "devnum": "3",
		"bDeviceClass": "00",
	}, old)
	writeDevice(t, root, "1-2", map[string]string{
		"idVendor": "046d", "idProduct": "c52b", "product": "Receiver", "bDeviceClass": "0x09",
	}, recent)
	writeDevice(t, root, "usb1", map[string]string{"product": "no ids"}, recent)

	got, err := usbDevicesAt(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d devices, want 2: %+v", len(got), got)
	}
	first, second := got[0], got[1]
	if first.Path != "1-2" || first.Vendor.String() != "046D" || first.Class != 9 || !first.HasClass {
		t.Errorf("newest device = %+v", first)
	}
	if second.Path != "1-1" || second.Product.String() != "8153" || second.Manufacturer != "Realtek" ||
		second.Name != "USB Ethernet" || second.Serial != "0001" || second.Bus != "1" || second.Dev != "3" {
		t.Errorf("older device = %+v", second)
	}
	if second.Class != 0 || !second.HasIfaceClass || second.InterfaceClass != 2 {
		t.Errorf("interface class = %d (%t), want the lowest interface's 2", second.InterfaceClass, second.HasIfaceClass)
	}
}

func TestUSBDevicesMissingRoot(t *testing.T) {
	if _, err := usbDevicesAt(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("want an error for a missing root")
	}
}
