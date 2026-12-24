//go:build linux

package host

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// The BlueZ D-Bus names this file uses.
const (
	bluezService     = "org.bluez"
	bluezAdapter     = "org.bluez.Adapter1"
	bluezDevice      = "org.bluez.Device1"
	bluezBattery     = "org.bluez.Battery1"
	dbusObjects      = "org.freedesktop.DBus.ObjectManager.GetManagedObjects"
	dbusPropertySet  = "org.freedesktop.DBus.Properties.Set"
	dbusNoService    = "org.freedesktop.DBus.Error.ServiceUnknown"
	bluezReadTimeout = 2 * time.Second
	// bluezConnectTimeout bounds Connect, which waits for the device to
	// answer and its profiles to come up.
	bluezConnectTimeout = 30 * time.Second
	bluezSetTimeout     = 5 * time.Second
)

// managedObjects is BlueZ's object tree: object path, then interface, then
// property.
type managedObjects map[dbus.ObjectPath]map[string]map[string]dbus.Variant

// Bluetooth reads the first Bluetooth adapter (by object path, so hci0
// before hci1) and every device it knows from BlueZ, in one call over the
// system bus. It returns ErrNoBluetooth, wrapped with the cause, when there is
// no system bus, no BlueZ, or no adapter.
//
// The daemon runs as the unprivileged cyberhud account. The system bus
// policy the package installs (dbus/cyberhud-bluetooth-*.conf, installed as
// /etc/dbus-1/system.d/cyberhud-bluetooth.conf) lets that account read BlueZ
// whether or not the admin allowed Bluetooth control.
func Bluetooth() (BluetoothState, error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return BluetoothState{}, fmt.Errorf("%w: system bus: %v", ErrNoBluetooth, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), bluezReadTimeout)
	defer cancel()
	var objects managedObjects
	err = conn.Object(bluezService, "/").CallWithContext(ctx, dbusObjects, 0).Store(&objects)
	if err != nil {
		var de dbus.Error
		if errors.As(err, &de) && de.Name == dbusNoService {
			return BluetoothState{}, fmt.Errorf("%w: bluetoothd is not running", ErrNoBluetooth)
		}
		return BluetoothState{}, fmt.Errorf("%w: %v", ErrNoBluetooth, err)
	}
	return parseBluetooth(objects)
}

// parseBluetooth picks the first adapter out of BlueZ's object tree, and
// the devices on it, in object path order.
func parseBluetooth(objects managedObjects) (BluetoothState, error) {
	paths := make([]string, 0, len(objects))
	for p := range objects {
		paths = append(paths, string(p))
	}
	sort.Strings(paths)

	var st BluetoothState
	found := false
	for _, p := range paths {
		props, ok := objects[dbus.ObjectPath(p)][bluezAdapter]
		if !ok {
			continue
		}
		st.Adapter = BluetoothAdapter{
			ID:           BluetoothAdapterID(p),
			Address:      BluetoothAddress(stringProp(props, "Address")),
			Name:         stringProp(props, "Alias"),
			Powered:      boolProp(props, "Powered"),
			Discoverable: boolProp(props, "Discoverable"),
			Pairable:     boolProp(props, "Pairable"),
			Discovering:  boolProp(props, "Discovering"),
		}
		found = true
		break
	}
	if !found {
		return BluetoothState{}, ErrNoBluetooth
	}
	for _, p := range paths {
		ifaces := objects[dbus.ObjectPath(p)]
		props, ok := ifaces[bluezDevice]
		if !ok {
			continue
		}
		if adapter, _ := props["Adapter"].Value().(dbus.ObjectPath); BluetoothAdapterID(adapter) != st.Adapter.ID {
			continue
		}
		d := BluetoothDevice{
			ID:        BluetoothDeviceID(p),
			Address:   BluetoothAddress(stringProp(props, "Address")),
			Name:      stringProp(props, "Alias"),
			Icon:      stringProp(props, "Icon"),
			Paired:    boolProp(props, "Paired"),
			Trusted:   boolProp(props, "Trusted"),
			Connected: boolProp(props, "Connected"),
		}
		if d.Name == "" {
			d.Name = string(d.Address)
		}
		if rssi, ok := props["RSSI"].Value().(int16); ok {
			d.RSSI, d.HasRSSI = DBm(rssi), true
		}
		if pct, ok := ifaces[bluezBattery]["Percentage"].Value().(byte); ok {
			d.Battery, d.HasBattery = BatteryPercent(min(int(pct), 100)), true
		}
		st.Devices = append(st.Devices, d)
	}
	return st, nil
}

// stringProp is the string property name, or "" when it is absent or not a
// string.
func stringProp(props map[string]dbus.Variant, name string) string {
	s, _ := props[name].Value().(string)
	return strings.TrimSpace(s)
}

// boolProp is the boolean property name, or false when it is absent or not
// a boolean.
func boolProp(props map[string]dbus.Variant, name string) bool {
	b, _ := props[name].Value().(bool)
	return b
}

// BluetoothConnect connects a paired device. It returns once the device is
// connected, or with the reason BlueZ gave.
//
// Connecting changes the host, so the system bus policy allows it only when
// the admin allowed Bluetooth control at install time.
func BluetoothConnect(id BluetoothDeviceID) error {
	return bluezCall(id, bluezDevice+".Connect", bluezConnectTimeout)
}

// BluetoothDisconnect disconnects a connected device.
func BluetoothDisconnect(id BluetoothDeviceID) error {
	return bluezCall(id, bluezDevice+".Disconnect", bluezConnectTimeout)
}

// BluetoothPower turns the adapter on or off.
func BluetoothPower(id BluetoothAdapterID, on bool) error {
	if !validBluezPath(string(id)) {
		return fmt.Errorf("host: invalid bluetooth adapter %q", id)
	}
	conn, err := dbus.SystemBus()
	if err != nil {
		return fmt.Errorf("host: bluetooth power: system bus: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), bluezSetTimeout)
	defer cancel()
	err = conn.Object(bluezService, dbus.ObjectPath(id)).
		CallWithContext(ctx, dbusPropertySet, 0, bluezAdapter, "Powered", dbus.MakeVariant(on)).Err
	if err != nil {
		return fmt.Errorf("host: bluetooth power %s: %w", id, err)
	}
	return nil
}

// bluezCall calls a method with no arguments on a BlueZ device.
func bluezCall(id BluetoothDeviceID, method string, timeout time.Duration) error {
	if !validBluezPath(string(id)) {
		return fmt.Errorf("host: invalid bluetooth device %q", id)
	}
	conn, err := dbus.SystemBus()
	if err != nil {
		return fmt.Errorf("host: %s: system bus: %w", method, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := conn.Object(bluezService, dbus.ObjectPath(id)).CallWithContext(ctx, method, 0).Err; err != nil {
		return fmt.Errorf("host: %s %s: %w", method, id, err)
	}
	return nil
}

// validBluezPath reports whether p is a valid object path under BlueZ's
// tree, so a caller cannot aim a call at another object.
func validBluezPath(p string) bool {
	return dbus.ObjectPath(p).IsValid() && strings.HasPrefix(p, "/org/bluez/")
}
