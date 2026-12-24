package system

import (
	"image"

	"github.com/databeast/cyberhud/displaymodes/system/source"
)

// SetSnapshotForTest makes BuildView draw the scripted identity that script
// returns, in place of the host's own; the status icons still come from the
// caller of BuildView.
func SetSnapshotForTest(script func() source.SystemSnapshot) {
	buildSnapshot = func(getIcon func(string) (*image.RGBA, bool)) source.SystemSnapshot {
		s := script()
		s.GetIcon = getIcon
		return s
	}
}

// ResetSnapshotForTest restores BuildView's reading of the host.
func ResetSnapshotForTest() { buildSnapshot = source.BuildSnapshot }
