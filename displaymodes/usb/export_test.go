package usb

import "github.com/databeast/cyberhud/display/style"

func RegisteredStyleNames() []string                { return usbRegistry.RegisteredNames() }
func UsbRegistryEnumerate() []style.Style[Snapshot] { return usbRegistry.Enumerate() }

// UsbRegistry is the usb style registry, for snapshot tests.
var UsbRegistry = usbRegistry

func LookupStyleForTest(name string) style.Style[Snapshot] {
	return usbRegistry.Lookup(name)
}
func SetTestMonitorState(snap Snapshot, p Policy) {
	policy.Set(p)
	monitorState.Lock()
	monitorState.snapshot = snap
	monitorState.lastScanAt = monitorState.now()
	monitorState.Unlock()
	// Drop the rescan the policy change queued, so the snapshot stands.
	monitorState.Lock()
	drainEventsLocked()
	monitorState.Unlock()
}
