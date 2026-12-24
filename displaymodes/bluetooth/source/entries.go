package source

import (
	"errors"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/runtime/host"
)

// Kind is what selecting an entry does.
type Kind int

// The entry kinds.
const (
	// KindInfo is a message row; selecting it does nothing.
	KindInfo Kind = iota
	// KindPowerOn is the row shown while the adapter is off; selecting it
	// turns the adapter on.
	KindPowerOn
	// KindDevice is a paired device; selecting it connects it, or
	// disconnects it when connected.
	KindDevice
)

// State is what an entry's row tells the user, which decides its marker
// and color.
type State int

// The row states.
const (
	StateInfo      State = iota // a message or the power row
	StateConnected              // a connected device
	StateIdle                   // a paired device not connected
	StateBusy                   // a connect, disconnect or power-on running
	StateFailed                 // the last action on this row failed
)

// Entry is one line of the list: the label it shows, its state, and what
// selecting it acts on.
type Entry struct {
	Label string
	Kind  Kind
	State State

	// Device is the device a KindDevice entry acts on, and Connected
	// whether it is connected now. Icon is the device's kind as BlueZ names
	// it.
	Device    host.BluetoothDeviceID
	Connected bool
	Icon      string
	// Battery is a connected device's charge, when it reports one.
	Battery    host.BatteryPercent
	HasBattery bool

	// Adapter is the adapter a KindPowerOn entry turns on.
	Adapter host.BluetoothAdapterID
}

// Target is the job key of the thing the entry acts on, "" for none.
func (e Entry) Target() Target {
	switch e.Kind {
	case KindDevice:
		return Target(e.Device)
	case KindPowerOn:
		return Target(e.Adapter)
	}
	return ""
}

// The messages shown in place of the list.
const (
	NoAdapterText = "No bluetooth adapter"
	NoPairedText  = "No paired devices"
	PowerOnText   = "Turn on bluetooth"
)

// Entries returns the list for a reading of the host, with the actions in
// jobs marked: a row turning the adapter on while it is off, then the
// paired devices, connected ones first, each group by name. A host without
// an adapter, or with no paired devices, gets one message row instead.
func Entries(r Reading, jobs map[Target]Job) []Entry {
	if r.Err != nil {
		text := NoAdapterText
		if !errors.Is(r.Err, host.ErrNoBluetooth) {
			text = "Bluetooth unavailable"
		}
		return []Entry{{Label: text}}
	}
	var out []Entry
	if !r.State.Adapter.Powered {
		out = append(out, powerEntry(r.State.Adapter.ID, jobs))
	}
	paired := r.State.Paired()
	sortDevices(paired)
	for _, d := range paired {
		out = append(out, deviceEntry(d, jobs))
	}
	if len(paired) == 0 {
		out = append(out, Entry{Label: NoPairedText})
	}
	return out
}

// powerEntry is the row that turns the adapter on.
func powerEntry(id host.BluetoothAdapterID, jobs map[Target]Job) Entry {
	e := Entry{Label: PowerOnText, Kind: KindPowerOn, Adapter: id}
	switch j, ok := jobs[Target(id)]; {
	case ok && j.Running:
		e.Label, e.State = "Turning on...", StateBusy
	case ok && j.Failed:
		e.Label, e.State = "Turn on failed", StateFailed
	}
	return e
}

// deviceEntry is a paired device's row. Its label is the device's name, or
// after a failed action what failed ("Pixel 8: connect failed"); its state
// lamp, kind icon and battery bar carry the rest.
func deviceEntry(d host.BluetoothDevice, jobs map[Target]Job) Entry {
	name := asciiName(d.Name)
	e := Entry{
		Label:      name,
		Kind:       KindDevice,
		Device:     d.ID,
		Connected:  d.Connected,
		Icon:       d.Icon,
		Battery:    d.Battery,
		HasBattery: d.HasBattery && d.Connected,
		State:      StateIdle,
	}
	j, hasJob := jobs[Target(d.ID)]
	switch {
	case hasJob && j.Running:
		e.State = StateBusy
	case hasJob && j.Failed:
		e.State, e.Label = StateFailed, name+": "+string(j.Op)+" failed"
	case d.Connected:
		e.State = StateConnected
	}
	return e
}

// sortDevices puts connected devices first, then orders each group by name,
// ignoring case, then by address.
func sortDevices(ds []host.BluetoothDevice) {
	sort.SliceStable(ds, func(i, j int) bool {
		a, b := ds[i], ds[j]
		if a.Connected != b.Connected {
			return a.Connected
		}
		an, bn := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if an != bn {
			return an < bn
		}
		return a.Address < b.Address
	})
}

// asciiName is a device name as the panel's ASCII-only fonts can draw it.
// Curly quotes and dashes, common in names phones give themselves
// ("Conrad’s iPhone"), become their ASCII forms; any other character
// becomes '?', so the name keeps its length rather than losing letters.
func asciiName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= ' ' && r <= '~':
			b.WriteRune(r)
		case r == '\t':
			b.WriteByte(' ')
		case r == '\u2018' || r == '\u2019':
			b.WriteByte('\'')
		case r == '\u201C' || r == '\u201D':
			b.WriteByte('"')
		case r == '\u2013' || r == '\u2014':
			b.WriteByte('-')
		default:
			b.WriteByte('?')
		}
	}
	return b.String()
}
