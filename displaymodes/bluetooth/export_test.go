package bluetooth

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// RegistryEnumerate exposes the registered bluetooth styles.
func RegistryEnumerate() []style.Style[source.Snapshot] { return bluetoothRegistry.Enumerate() }

// SetBluetoothForTest replaces the reader instances are built with, and
// returns a restore func.
func SetBluetoothForTest(list source.Lister) (restore func()) {
	prev := readBluetooth
	readBluetooth = list
	return func() { readBluetooth = prev }
}
