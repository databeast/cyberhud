package attract_shapes

import (
	"github.com/databeast/cyberhud/display/modes/attract_shapes/source"
	"github.com/databeast/cyberhud/display/style"
)

type Policy = source.Policy

func SnapshotStyles() []style.Style[source.Snapshot, source.Policy] {
	return shapesRegistry.Enumerate()
}
