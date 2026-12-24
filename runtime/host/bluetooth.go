package host

import "errors"

// BluetoothAdapterID names a Bluetooth adapter on the host: its BlueZ object
// path, such as "/org/bluez/hci0".
type BluetoothAdapterID string

// BluetoothDeviceID names a device BlueZ knows: its object path, such as
// "/org/bluez/hci0/dev_AA_BB_CC_DD_EE_FF".
type BluetoothDeviceID string

// BluetoothAddress is a Bluetooth device address, "AA:BB:CC:DD:EE:FF".
type BluetoothAddress string

// BatteryPercent is a battery charge level, 0 to 100.
type BatteryPercent int

// ErrNoBluetooth is Bluetooth's error when the host has no Bluetooth adapter,
// or no BlueZ to ask about one.
var ErrNoBluetooth = errors.New("host: no bluetooth adapter")

// BluetoothAdapter is the state of the host's Bluetooth adapter.
type BluetoothAdapter struct {
	ID      BluetoothAdapterID
	Address BluetoothAddress
	// Name is the adapter's alias, the name other devices see.
	Name         string
	Powered      bool
	Discoverable bool
	Pairable     bool
	Discovering  bool
}

// BluetoothDevice is one device the adapter knows: paired, or seen by a
// discovery.
type BluetoothDevice struct {
	ID      BluetoothDeviceID
	Address BluetoothAddress
	// Name is the device's alias: the name the user gave it, else the name
	// it announces, else its address.
	Name string
	// Icon is the device's kind as BlueZ names it, such as "input-keyboard"
	// or "audio-headset"; "" when unknown.
	Icon      string
	Paired    bool
	Trusted   bool
	Connected bool
	// Battery is the device's charge, when it reports one (HasBattery). Only
	// a connected device does.
	Battery    BatteryPercent
	HasBattery bool
	// RSSI is the signal strength of the last advertisement seen, when one
	// was (HasRSSI). BlueZ reports it only while discovering.
	RSSI    DBm
	HasRSSI bool
}

// BluetoothState is the host's first Bluetooth adapter and every device it
// knows.
type BluetoothState struct {
	Adapter BluetoothAdapter
	Devices []BluetoothDevice
}

// Paired returns the paired devices, in the order Bluetooth listed them.
func (s BluetoothState) Paired() []BluetoothDevice {
	var out []BluetoothDevice
	for _, d := range s.Devices {
		if d.Paired {
			out = append(out, d)
		}
	}
	return out
}
