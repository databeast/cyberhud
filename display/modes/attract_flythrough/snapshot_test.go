package attract_flythrough

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attractkit/kittest"
)

// TestSnapshotsPNG renders one still per registered style.
func TestSnapshotsPNG(t *testing.T) { kittest.PNGSnapshots(t, Mode) }

// TestSnapshotsGIF records the scene's full run on the standard panels.
func TestSnapshotsGIF(t *testing.T) { kittest.GIFSnapshots(t, Mode) }
