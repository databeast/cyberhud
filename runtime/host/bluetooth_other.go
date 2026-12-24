//go:build !linux

package host

// Bluetooth returns ErrNoBluetooth off Linux (no BlueZ).
func Bluetooth() (BluetoothState, error) { return BluetoothState{}, ErrNoBluetooth }

// BluetoothConnect returns ErrNoBluetooth off Linux.
func BluetoothConnect(BluetoothDeviceID) error { return ErrNoBluetooth }

// BluetoothDisconnect returns ErrNoBluetooth off Linux.
func BluetoothDisconnect(BluetoothDeviceID) error { return ErrNoBluetooth }

// BluetoothPower returns ErrNoBluetooth off Linux.
func BluetoothPower(BluetoothAdapterID, bool) error { return ErrNoBluetooth }
