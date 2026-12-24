package bluetooth_test

import (
	"os"
	"testing"

	"github.com/databeast/cyberhud/displaymodes/bluetooth"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// scriptedBluetooth is what every test reads: a powered adapter with a
// keyboard connected at a healthy charge, headphones connected and low, two
// paired devices not connected, and one discovered but not paired, which the
// list leaves out. No test reads the adapter of the machine it runs on, so
// snapshots are the same everywhere.
func scriptedBluetooth() source.Reading {
	const adapter = "/org/bluez/hci0"
	dev := func(name, n string) host.BluetoothDevice {
		return host.BluetoothDevice{
			ID:      host.BluetoothDeviceID(adapter + "/dev_AA_00_00_00_00_" + n),
			Address: host.BluetoothAddress("AA:00:00:00:00:" + n),
			Name:    name,
			Paired:  true,
		}
	}
	keys := dev("MX Keys", "01")
	keys.Icon, keys.Connected, keys.Battery, keys.HasBattery = "input-keyboard", true, 80, true
	phones := dev("WH-1000XM4", "02")
	phones.Icon, phones.Connected, phones.Battery, phones.HasBattery = "audio-headset", true, 15, true
	pad := dev("Xbox Controller", "03")
	pad.Icon = "input-gaming"
	phone := dev("Pixel 8", "04")
	phone.Icon = "phone"
	stranger := dev("LE-Speaker", "05")
	stranger.Icon = "audio-card"
	stranger.Paired = false
	return source.Reading{State: host.BluetoothState{
		Adapter: host.BluetoothAdapter{ID: adapter, Address: "B8:27:EB:00:00:00", Name: "cyberdeck", Powered: true, Pairable: true},
		Devices: []host.BluetoothDevice{pad, keys, stranger, phone, phones},
	}}
}

func TestMain(m *testing.M) {
	restore := bluetooth.SetBluetoothForTest(scriptedBluetooth)
	code := m.Run()
	restore()
	os.Exit(code)
}
