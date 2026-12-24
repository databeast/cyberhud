package bluetooth

import (
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// The bluetooth mode's actions. Select acts on the selected row at once, with
// no confirming press: connecting and disconnecting are undone by selecting
// the row again.
const (
	actSelect  action.ID = "select"
	actNextRow action.ID = "next_row"
	actPrevRow action.ID = "prev_row"
)

// actions are the mode's advertised actions, in priority order. A panel's
// baseline bindings give its inputs the actions in this order, so a panel
// with two buttons gets select and next item.
var actions = []action.Def{
	{ID: actSelect, Label: "Select"},
	{ID: actNextRow, Label: "Next item"},
	{ID: actPrevRow, Label: "Previous item"},
}

// connect, disconnect and powerOn change the host's Bluetooth state. Tests
// replace them.
var (
	connect    = host.BluetoothConnect
	disconnect = host.BluetoothDisconnect
	powerOn    = func(id host.BluetoothAdapterID) error { return host.BluetoothPower(id, true) }
)

// Invoke implements modeapi.Actor. Moving the selection clears any failure
// report, as the menu's does.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actSelect:
		i.selectEntry()
	case actNextRow:
		i.cursor++
		i.jobs.ClearFailed()
	case actPrevRow:
		i.cursor--
		i.jobs.ClearFailed()
	}
}

// selectEntry starts the selected row's action in the background: connect
// or disconnect a device, or turn the adapter on. A row whose action is
// still running ignores the press. When the action ends, the reader reads
// the host again so the new state shows at once.
func (i *instance) selectEntry() {
	if i.cursor < 0 || i.cursor >= len(i.shown) {
		return
	}
	e := i.shown[i.cursor]
	var (
		op source.Op
		do func() error
	)
	switch e.Kind {
	case source.KindDevice:
		dev := e.Device
		if e.Connected {
			op, do = source.OpDisconnect, func() error { return disconnect(dev) }
		} else {
			op, do = source.OpConnect, func() error { return connect(dev) }
		}
	case source.KindPowerOn:
		adapter := e.Adapter
		op, do = source.OpPowerOn, func() error { return powerOn(adapter) }
	default:
		return
	}
	i.jobs.Start(e.Target(), op, do, i.reader.Refresh)
}
