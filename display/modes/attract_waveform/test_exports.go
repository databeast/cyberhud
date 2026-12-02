package attract_waveform

import (
	"github.com/databeast/cyberhud/display/modes/attract_waveform/source"
	"github.com/databeast/cyberhud/display/style"
)

type Policy = source.Policy

func DefaultPolicy() source.Policy { return source.DefaultPolicy() }

func SnapshotStyles() []style.Style[source.Data, source.Policy] {
	return waveformRegistry.Enumerate()
}
