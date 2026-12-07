package attract_matrix

import (
	"github.com/databeast/cyberhud/display/modes/attract_matrix/source"
	"github.com/databeast/cyberhud/display/style"
)

type Policy = source.Policy
type MatrixSnapshot = source.MatrixSnapshot

func NormalizePolicy(p source.Policy) source.Policy { return normalizePolicy(p) }

func SnapshotPolicyForTest() map[string]interface{} { return matrixSnapshotter{}.SnapshotPolicy() }

func RestorePolicyForTest(data map[string]interface{}) error {
	return matrixSnapshotter{}.RestorePolicy(data)
}

func SnapshotStyles() []style.Style[source.MatrixSnapshot, source.Policy] {
	return matrixRegistry.Enumerate()
}

// ResetDerivedCaches clears the panel-type and font caches, which are derived
// from panel hints and shared across instances. Animation state needs no
// reset: each State starts fresh.
func ResetDerivedCaches() {
	cachedPanelTypeSet = false
	source.ResetFontCache()
}
