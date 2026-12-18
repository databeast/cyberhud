package cyberhudd

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	stemmasource "github.com/databeast/cyberhud/display/modes/stemma/source"
	systemdsource "github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/panels"
	hostport "github.com/databeast/cyberhud/runtime"
	"github.com/databeast/cyberhud/runtime/ui"
)

// hostLifecycle adapts the systemd mode's boot and shutdown tracking to
// runtime.HostLifecycle.
type hostLifecycle struct{}

func (hostLifecycle) ShuttingDown(now time.Time) bool {
	return systemdsource.PendingShutdown(now) != systemdsource.ShutdownNone
}

// modeControl adapts the RegionManager to runtime.ModeControl for the cycle
// mode.
type modeControl struct{ rm *region.RegionManager }

func (c modeControl) Modes(index int) ([]modeapi.ModeID, bool) {
	r, ok := c.rm.Region(index)
	if !ok {
		return nil, false
	}
	modes := r.Modes()
	out := make([]modeapi.ModeID, len(modes))
	for i, m := range modes {
		out[i] = modeapi.ModeID(m)
	}
	return out, true
}

func (c modeControl) Current(index int) modeapi.ModeID {
	return modeapi.ModeID(c.rm.CurrentMode(index))
}

func (c modeControl) Next(index int) (modeapi.ModeID, error) { return c.rm.Next(index) }

// inputSet returns the optional inputs the panel wires, for ui.BuildInputMapper.
func inputSet(p panels.InputPins) ui.InputSet {
	var s ui.InputSet
	for _, pin := range []struct {
		name string
		in   ui.InputSet
	}{{p.Key1, ui.HasKey1}, {p.Key2, ui.HasKey2}, {p.Key3, ui.HasKey3}, {p.JoyPressed, ui.HasJoyPress}} {
		if strings.TrimSpace(pin.name) != "" {
			s |= pin.in
		}
	}
	return s
}

// stemmaReader adapts the stemma mode's shared scanner to runtime.StemmaReader.
type stemmaReader struct{}

func (stemmaReader) StemmaDevices() []hostport.StemmaDevice {
	sc := stemmasource.Current()
	if sc == nil {
		return nil
	}
	devs := sc.Devices()
	out := make([]hostport.StemmaDevice, len(devs))
	for i, d := range devs {
		out[i] = hostport.StemmaDevice{Bus: d.Bus, Name: d.Name, Addr: d.Addr, Present: d.Present}
	}
	return out
}
