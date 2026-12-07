package attract_geometric

import (
	"github.com/databeast/cyberhud/display/modes/attract_geometric/source"
	"github.com/databeast/cyberhud/display/modes/attract_geometric/styles"
	"github.com/databeast/cyberhud/display/style"
)

func SnapshotStyles() []style.Style[source.GeometricFrame, source.Policy] {
	return styles.Registry().Enumerate()
}
